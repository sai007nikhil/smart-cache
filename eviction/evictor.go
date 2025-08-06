package eviction

import "github.com/nchennoor/smart-cache/cache"

type Evictor interface {
	ShouldEvict(currentSize, maxSize int64) bool
	SelectVictim(entries map[string]*cache.Entry) string
	OnAccess(entry *cache.Entry)
	OnAdd(entry *cache.Entry)
	OnRemove(entry *cache.Entry)
	Name() string
}