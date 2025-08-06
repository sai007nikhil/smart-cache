// Copyright (c) 2025 Sai Nikhil Chennoor
// 
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
// 
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.

package cache

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Common cache errors
var (
	ErrKeyNotFound = errors.New("key not found")
	ErrCacheFull   = errors.New("cache is full")  
	ErrKeyExists   = errors.New("key already exists")
	// TODO: Add ErrValueTooLarge for oversized values
	// TODO: Add ErrInvalidKey for validation failures
)

// Stats holds cache statistics and metrics
// TODO: Add P95/P99 latency metrics
// TODO: Track eviction reasons (size vs TTL)
type Stats struct {
	Hits        uint64
	Misses      uint64
	Sets        uint64
	Deletes     uint64
	Evictions   uint64
	CurrentSize int64
	MaxSize     int64
	EntryCount  int
}

// Evictor defines the interface for cache eviction policies
// Implementations include LRU, LFU, and Hybrid strategies
type Evictor interface {
	ShouldEvict(currentSize, maxSize int64) bool
	SelectVictim(entries map[string]*Entry) string
	OnAccess(entry *Entry)
	OnAdd(entry *Entry)
	OnRemove(entry *Entry)
	Name() string
}

// PersistenceManager handles cache persistence to disk
// TODO: Add batch save/load operations for better performance
type PersistenceManager interface {
	Save(key string, entry *Entry) error
	Delete(key string) error
	LoadAll() (map[string]*Entry, error)
	Close() error
}

// Cache is the main in-memory cache implementation
// Thread-safe with fine-grained locking for concurrent access
type Cache struct {
	entries     map[string]*Entry  // Main storage - TODO: Consider sharding for better concurrency
	mu          sync.RWMutex       // FIXME: Could use sync.Map for specific workloads
	maxSize     int64              // Maximum cache size in bytes
	currentSize int64              // Current cache size - TODO: Make atomic for accuracy
	stats       Stats               // Cache statistics
	evictor     Evictor            // Eviction policy implementation
	defaultTTL  time.Duration      // Default TTL for new entries
	stopGC      chan struct{}      // Signal to stop GC goroutine
	gcInterval  time.Duration      // FIXME: Make GC interval adaptive based on load
	persistence PersistenceManager // Optional persistence layer
}

// Options configures cache initialization
// TODO: Add options for compression and encryption
type Options struct {
	MaxSize     int64
	Evictor     Evictor
	DefaultTTL  time.Duration
	GCInterval  time.Duration
	Persistence PersistenceManager
}

// New creates a new cache instance with the given options
func New(opts Options) *Cache {
	// Set default values if not provided
	// TODO: Make these defaults configurable via constants
	if opts.MaxSize <= 0 {
		opts.MaxSize = 100 * 1024 * 1024 // 100MB default
	}
	if opts.GCInterval <= 0 {
		opts.GCInterval = 1 * time.Minute // TODO: Adjust based on TTL patterns
	}
	
	c := &Cache{
		entries:     make(map[string]*Entry),
		maxSize:     opts.MaxSize,
		evictor:     opts.Evictor,
		defaultTTL:  opts.DefaultTTL,
		stopGC:      make(chan struct{}),
		gcInterval:  opts.GCInterval,
		persistence: opts.Persistence,
	}
	
	c.stats.MaxSize = opts.MaxSize
	
	// Load existing entries from persistence if configured
	// FIXME: This could be slow for large datasets - consider lazy loading
	if opts.Persistence != nil {
		entries, err := opts.Persistence.LoadAll()
		if err == nil { // TODO: Log warning if load fails
			// Restore non-expired entries
			// TODO: Batch this operation for better performance
			for key, entry := range entries {
				if !entry.IsExpired() { // Skip expired entries
					c.entries[key] = entry
					c.currentSize += entry.Size
					if c.evictor != nil {
						c.evictor.OnAdd(entry)
					}
				}
			}
		}
	}
	
	// Start background garbage collector for TTL cleanup
	// NOTE: This runs in a separate goroutine
	if opts.DefaultTTL > 0 || opts.GCInterval > 0 {
		go c.runGarbageCollector()
	}
	
	return c
}

// Set adds or updates a cache entry with the default TTL
func (c *Cache) Set(key string, value interface{}, size int64) error {
	return c.SetWithTTL(key, value, size, c.defaultTTL)
}

// SetWithTTL adds or updates a cache entry with a specific TTL
// TODO: Add support for conditional sets (if-not-exists)
func (c *Cache) SetWithTTL(key string, value interface{}, size int64, ttl time.Duration) error {
	if size > c.maxSize {
		return fmt.Errorf("entry size %d exceeds max cache size %d", size, c.maxSize)
	}
	
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if existingEntry, exists := c.entries[key]; exists {
		c.currentSize -= existingEntry.Size
		if c.evictor != nil {
			c.evictor.OnRemove(existingEntry)
		}
	}
	
	for c.evictor != nil && c.currentSize+size > c.maxSize && c.evictor.ShouldEvict(c.currentSize+size, c.maxSize) {
		victimKey := c.evictor.SelectVictim(c.entries)
		if victimKey == "" {
			return ErrCacheFull
		}
		c.evictEntry(victimKey)
	}
	
	if c.currentSize+size > c.maxSize {
		return ErrCacheFull
	}
	
	entry := NewEntry(key, value, size, ttl)
	c.entries[key] = entry
	c.currentSize += size
	c.stats.Sets++
	
	if c.evictor != nil {
		c.evictor.OnAdd(entry)
	}
	
	// Persist asynchronously to avoid blocking
	// NOTE: This could lead to data loss on crash before persistence completes
	if c.persistence != nil {
		go c.persistence.Save(key, entry) // TODO: Add error handling for persistence failures
	}
	
	return nil
}

// Get retrieves a value from the cache
// Returns ErrKeyNotFound if key doesn't exist or has expired
func (c *Cache) Get(key string) (interface{}, error) {
	// Use read lock for better concurrency
	c.mu.RLock()
	entry, exists := c.entries[key]
	c.mu.RUnlock()
	
	if !exists {
		c.mu.Lock()
		c.stats.Misses++ // Track cache miss
		c.mu.Unlock()
		return nil, ErrKeyNotFound
	}
	
	// Check TTL expiration
	// TODO: Consider lazy deletion instead of checking on every access
	if entry.IsExpired() {
		c.mu.Lock()
		c.evictEntry(key) // Remove expired entry
		c.stats.Misses++ 
		c.mu.Unlock()
		return nil, ErrKeyNotFound
	}
	
	value := entry.GetValue()
	
	c.mu.Lock()
	c.stats.Hits++
	if c.evictor != nil {
		c.evictor.OnAccess(entry)
	}
	c.mu.Unlock()
	
	return value, nil
}

// Delete removes an entry from the cache
// FIXME: Should this return success if key doesn't exist? 
func (c *Cache) Delete(key string) error {
	c.mu.Lock()
	defer c.mu.Unlock() // Ensure unlock even on panic
	
	entry, exists := c.entries[key]
	if !exists {
		return ErrKeyNotFound
	}
	
	c.evictEntry(key)
	c.stats.Deletes++
	
	if c.evictor != nil {
		c.evictor.OnRemove(entry)
	}
	
	if c.persistence != nil {
		go c.persistence.Delete(key)
	}
	
	return nil
}

func (c *Cache) evictEntry(key string) {
	entry, exists := c.entries[key]
	if !exists {
		return
	}
	
	delete(c.entries, key)
	c.currentSize -= entry.Size
	c.stats.Evictions++
}

func (c *Cache) GetStats() Stats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	stats := c.stats
	stats.CurrentSize = c.currentSize
	stats.EntryCount = len(c.entries)
	return stats
}

func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.entries = make(map[string]*Entry)
	c.currentSize = 0
	c.stats = Stats{MaxSize: c.maxSize}
}

func (c *Cache) runGarbageCollector() {
	ticker := time.NewTicker(c.gcInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			c.cleanupExpiredEntries()
		case <-c.stopGC:
			return
		}
	}
}

func (c *Cache) cleanupExpiredEntries() {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	keysToDelete := []string{}
	for key, entry := range c.entries {
		if entry.IsExpired() {
			keysToDelete = append(keysToDelete, key)
		}
	}
	
	for _, key := range keysToDelete {
		c.evictEntry(key)
	}
}

func (c *Cache) Close() {
	close(c.stopGC)
	
	if c.persistence != nil {
		c.persistence.Close()
	}
}