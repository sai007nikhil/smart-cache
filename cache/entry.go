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
	"sync"
	"time"
)

// Entry represents a single cache entry with metadata
// TODO: Add support for entry versioning
type Entry struct {
	Key          string       // Cache key
	Value        interface{} // Stored value - can be any type
	Size         int64       // Size in bytes for memory management
	CreatedAt    time.Time   // When entry was created
	LastAccessed time.Time   // Last access time for LRU
	AccessCount  uint64      // Total access count for LFU
	TTL          time.Duration // Time to live
	ExpiresAt    time.Time   // Absolute expiration time
	mu           sync.RWMutex // Per-entry lock for fine-grained concurrency
	// TODO: Add checksum for data integrity
	// FIXME: Consider using atomic operations for AccessCount
}

// NewEntry creates a new cache entry with the given parameters
// TODO: Add option to compress large values
func NewEntry(key string, value interface{}, size int64, ttl time.Duration) *Entry {
	now := time.Now()
	// Initialize entry with metadata
	entry := &Entry{
		Key:          key,
		Value:        value,
		Size:         size,
		CreatedAt:    now,
		LastAccessed: now,
		AccessCount:  1,
		TTL:          ttl,
	}
	
	if ttl > 0 {
		entry.ExpiresAt = now.Add(ttl)
	}
	
	return entry
}

func (e *Entry) Touch() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.LastAccessed = time.Now()
	e.AccessCount++
}

func (e *Entry) IsExpired() bool {
	if e.TTL <= 0 {
		return false
	}
	return time.Now().After(e.ExpiresAt)
}

func (e *Entry) GetValue() interface{} {
	e.Touch()
	return e.Value
}

func (e *Entry) GetAccessCount() uint64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.AccessCount
}

func (e *Entry) GetLastAccessed() time.Time {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.LastAccessed
}

func (e *Entry) GetRecencyScore() float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return float64(time.Since(e.LastAccessed).Milliseconds())
}

func (e *Entry) GetFrequencyScore() float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	timeSinceCreation := time.Since(e.CreatedAt).Seconds()
	if timeSinceCreation < 1 {
		timeSinceCreation = 1
	}
	return float64(e.AccessCount) / timeSinceCreation
}