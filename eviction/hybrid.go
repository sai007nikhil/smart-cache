package eviction

import (
	"math"
	"sync"
	
	"github.com/nchennoor/smart-cache/cache"
)

type HybridEvictor struct {
	entries       map[string]*hybridEntry
	alpha         float64
	beta          float64
	mu            sync.RWMutex
	minRecency    float64
	maxRecency    float64
	minFrequency  float64
	maxFrequency  float64
}

type hybridEntry struct {
	key            string
	recencyScore   float64
	frequencyScore float64
	hybridScore    float64
}

type HybridConfig struct {
	Alpha float64
	Beta  float64
}

func NewHybridEvictor(config HybridConfig) *HybridEvictor {
	if config.Alpha == 0 && config.Beta == 0 {
		config.Alpha = 0.5
		config.Beta = 0.5
	}
	
	sum := config.Alpha + config.Beta
	if sum > 0 {
		config.Alpha = config.Alpha / sum
		config.Beta = config.Beta / sum
	}
	
	return &HybridEvictor{
		entries:      make(map[string]*hybridEntry),
		alpha:        config.Alpha,
		beta:         config.Beta,
		minRecency:   math.MaxFloat64,
		maxRecency:   0,
		minFrequency: math.MaxFloat64,
		maxFrequency: 0,
	}
}

func (h *HybridEvictor) ShouldEvict(currentSize, maxSize int64) bool {
	return currentSize > maxSize && len(h.entries) > 0
}

func (h *HybridEvictor) SelectVictim(entries map[string]*cache.Entry) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if len(h.entries) == 0 {
		return ""
	}
	
	h.updateScores(entries)
	
	var victimKey string
	minScore := math.MaxFloat64
	
	for key, hEntry := range h.entries {
		if _, exists := entries[key]; !exists {
			delete(h.entries, key)
			continue
		}
		
		if hEntry.hybridScore < minScore {
			minScore = hEntry.hybridScore
			victimKey = key
		}
	}
	
	return victimKey
}

func (h *HybridEvictor) OnAccess(entry *cache.Entry) {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	hEntry, exists := h.entries[entry.Key]
	if !exists {
		hEntry = &hybridEntry{key: entry.Key}
		h.entries[entry.Key] = hEntry
	}
	
	hEntry.recencyScore = entry.GetRecencyScore()
	hEntry.frequencyScore = entry.GetFrequencyScore()
	
	h.updateMinMax(hEntry)
	h.calculateHybridScore(hEntry)
}

func (h *HybridEvictor) OnAdd(entry *cache.Entry) {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	hEntry := &hybridEntry{
		key:            entry.Key,
		recencyScore:   entry.GetRecencyScore(),
		frequencyScore: entry.GetFrequencyScore(),
	}
	
	h.entries[entry.Key] = hEntry
	h.updateMinMax(hEntry)
	h.calculateHybridScore(hEntry)
}

func (h *HybridEvictor) OnRemove(entry *cache.Entry) {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	delete(h.entries, entry.Key)
}

func (h *HybridEvictor) updateScores(entries map[string]*cache.Entry) {
	h.minRecency = math.MaxFloat64
	h.maxRecency = 0
	h.minFrequency = math.MaxFloat64
	h.maxFrequency = 0
	
	for key, hEntry := range h.entries {
		if entry, exists := entries[key]; exists {
			hEntry.recencyScore = entry.GetRecencyScore()
			hEntry.frequencyScore = entry.GetFrequencyScore()
			h.updateMinMax(hEntry)
		}
	}
	
	for _, hEntry := range h.entries {
		h.calculateHybridScore(hEntry)
	}
}

func (h *HybridEvictor) updateMinMax(hEntry *hybridEntry) {
	if hEntry.recencyScore < h.minRecency {
		h.minRecency = hEntry.recencyScore
	}
	if hEntry.recencyScore > h.maxRecency {
		h.maxRecency = hEntry.recencyScore
	}
	if hEntry.frequencyScore < h.minFrequency {
		h.minFrequency = hEntry.frequencyScore
	}
	if hEntry.frequencyScore > h.maxFrequency {
		h.maxFrequency = hEntry.frequencyScore
	}
}

func (h *HybridEvictor) calculateHybridScore(hEntry *hybridEntry) {
	normalizedRecency := h.normalizeScore(hEntry.recencyScore, h.minRecency, h.maxRecency, true)
	normalizedFrequency := h.normalizeScore(hEntry.frequencyScore, h.minFrequency, h.maxFrequency, false)
	
	hEntry.hybridScore = h.alpha*normalizedRecency + h.beta*normalizedFrequency
}

func (h *HybridEvictor) normalizeScore(value, min, max float64, inverse bool) float64 {
	if max == min {
		return 0.5
	}
	
	normalized := (value - min) / (max - min)
	
	if inverse {
		normalized = 1 - normalized
	}
	
	return normalized
}

func (h *HybridEvictor) Name() string {
	return "Hybrid"
}