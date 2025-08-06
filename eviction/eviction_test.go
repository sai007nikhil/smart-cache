package eviction

import (
	"fmt"
	"testing"
	"time"
	
	"github.com/nchennoor/smart-cache/cache"
)

func TestLRUEviction(t *testing.T) {
	lru := NewLRUEvictor()
	
	entries := make(map[string]*cache.Entry)
	
	entry1 := cache.NewEntry("key1", "value1", 10, 0)
	entry2 := cache.NewEntry("key2", "value2", 10, 0)
	entry3 := cache.NewEntry("key3", "value3", 10, 0)
	
	entries["key1"] = entry1
	entries["key2"] = entry2
	entries["key3"] = entry3
	
	lru.OnAdd(entry1)
	time.Sleep(10 * time.Millisecond)
	lru.OnAdd(entry2)
	time.Sleep(10 * time.Millisecond)
	lru.OnAdd(entry3)
	
	lru.OnAccess(entry1)
	
	victim := lru.SelectVictim(entries)
	if victim != "key2" {
		t.Errorf("Expected key2 to be selected for eviction, got %s", victim)
	}
	
	lru.OnRemove(entries[victim])
	delete(entries, victim)
	
	victim = lru.SelectVictim(entries)
	if victim != "key3" {
		t.Errorf("Expected key3 to be selected for eviction after key2 removal, got %s", victim)
	}
}

func TestLFUEviction(t *testing.T) {
	lfu := NewLFUEvictor()
	
	entries := make(map[string]*cache.Entry)
	
	entry1 := cache.NewEntry("key1", "value1", 10, 0)
	entry2 := cache.NewEntry("key2", "value2", 10, 0)
	entry3 := cache.NewEntry("key3", "value3", 10, 0)
	
	entry1.Touch()
	entry1.Touch()
	entry3.Touch()
	
	entries["key1"] = entry1
	entries["key2"] = entry2
	entries["key3"] = entry3
	
	lfu.OnAdd(entry1)
	lfu.OnAdd(entry2)
	lfu.OnAdd(entry3)
	
	victim := lfu.SelectVictim(entries)
	if victim != "key2" {
		t.Errorf("Expected key2 (least frequently used) to be selected for eviction, got %s", victim)
	}
}

func TestHybridEviction(t *testing.T) {
	hybrid := NewHybridEvictor(HybridConfig{
		Alpha: 0.5,
		Beta:  0.5,
	})
	
	entries := make(map[string]*cache.Entry)
	
	entry1 := cache.NewEntry("key1", "value1", 10, 0)
	entry2 := cache.NewEntry("key2", "value2", 10, 0)
	entry3 := cache.NewEntry("key3", "value3", 10, 0)
	
	entries["key1"] = entry1
	entries["key2"] = entry2
	entries["key3"] = entry3
	
	hybrid.OnAdd(entry1)
	time.Sleep(10 * time.Millisecond)
	hybrid.OnAdd(entry2)
	time.Sleep(10 * time.Millisecond)
	hybrid.OnAdd(entry3)
	
	entry1.Touch()
	entry1.Touch()
	entry1.Touch()
	hybrid.OnAccess(entry1)
	
	entry3.Touch()
	hybrid.OnAccess(entry3)
	
	victim := hybrid.SelectVictim(entries)
	if victim == "" {
		t.Error("Expected a victim to be selected")
	}
	
	if hybrid.Name() != "Hybrid" {
		t.Errorf("Expected evictor name to be 'Hybrid', got %s", hybrid.Name())
	}
}

func TestEvictorShouldEvict(t *testing.T) {
	evictors := []struct {
		name    string
		evictor Evictor
	}{
		{"LRU", NewLRUEvictor()},
		{"LFU", NewLFUEvictor()},
		{"Hybrid", NewHybridEvictor(HybridConfig{Alpha: 0.5, Beta: 0.5})},
	}
	
	for _, tc := range evictors {
		t.Run(tc.name, func(t *testing.T) {
			entry := cache.NewEntry("key", "value", 10, 0)
			tc.evictor.OnAdd(entry)
			
			if !tc.evictor.ShouldEvict(150, 100) {
				t.Errorf("%s: Expected ShouldEvict to return true when current > max", tc.name)
			}
			
			if tc.evictor.ShouldEvict(50, 100) {
				t.Errorf("%s: Expected ShouldEvict to return false when current < max", tc.name)
			}
		})
	}
}

func BenchmarkLRUEvictor(b *testing.B) {
	lru := NewLRUEvictor()
	entries := make(map[string]*cache.Entry)
	
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("key%d", i)
		entry := cache.NewEntry(key, "value", 10, 0)
		entries[key] = entry
		lru.OnAdd(entry)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		victim := lru.SelectVictim(entries)
		if victim != "" {
			lru.OnRemove(entries[victim])
			entry := cache.NewEntry(victim, "value", 10, 0)
			entries[victim] = entry
			lru.OnAdd(entry)
		}
	}
}

func BenchmarkLFUEvictor(b *testing.B) {
	lfu := NewLFUEvictor()
	entries := make(map[string]*cache.Entry)
	
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("key%d", i)
		entry := cache.NewEntry(key, "value", 10, 0)
		entries[key] = entry
		lfu.OnAdd(entry)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		victim := lfu.SelectVictim(entries)
		if victim != "" {
			lfu.OnRemove(entries[victim])
			entry := cache.NewEntry(victim, "value", 10, 0)
			entries[victim] = entry
			lfu.OnAdd(entry)
		}
	}
}

func BenchmarkHybridEvictor(b *testing.B) {
	hybrid := NewHybridEvictor(HybridConfig{Alpha: 0.5, Beta: 0.5})
	entries := make(map[string]*cache.Entry)
	
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("key%d", i)
		entry := cache.NewEntry(key, "value", 10, 0)
		entries[key] = entry
		hybrid.OnAdd(entry)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		victim := hybrid.SelectVictim(entries)
		if victim != "" {
			hybrid.OnRemove(entries[victim])
			entry := cache.NewEntry(victim, "value", 10, 0)
			entries[victim] = entry
			hybrid.OnAdd(entry)
		}
	}
}