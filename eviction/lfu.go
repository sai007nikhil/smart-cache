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

package eviction

import (
	"container/heap"
	"sync"
	"time"
	
	"github.com/nchennoor/smart-cache/cache"
)

// lfuNode represents an entry in the LFU frequency heap
// TODO: Consider adding a decay factor for frequency over time
type lfuNode struct {
	key       string
	frequency uint64    // Access count
	timestamp time.Time // Last access time for tie-breaking
	index     int       // Index in heap for efficient updates
}

// minHeap implements heap.Interface for LFU eviction
// Entries with lowest frequency are at the top
type minHeap []*lfuNode

func (h minHeap) Len() int { return len(h) }

// Less compares nodes by frequency, using timestamp as tiebreaker
// FIXME: Consider using access pattern instead of just timestamp
func (h minHeap) Less(i, j int) bool {
	if h[i].frequency == h[j].frequency {
		return h[i].timestamp.Before(h[j].timestamp) // Older items evicted first on tie
	}
	return h[i].frequency < h[j].frequency
}

func (h minHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *minHeap) Push(x interface{}) {
	n := len(*h)
	node := x.(*lfuNode)
	node.index = n
	*h = append(*h, node)
}

func (h *minHeap) Pop() interface{} {
	old := *h
	n := len(old)
	node := old[n-1]
	old[n-1] = nil
	node.index = -1
	*h = old[0 : n-1]
	return node
}

type LFUEvictor struct {
	heap      minHeap
	keyToNode map[string]*lfuNode
	mu        sync.Mutex
}

func NewLFUEvictor() *LFUEvictor {
	return &LFUEvictor{
		heap:      make(minHeap, 0),
		keyToNode: make(map[string]*lfuNode),
	}
}

func (l *LFUEvictor) ShouldEvict(currentSize, maxSize int64) bool {
	return currentSize > maxSize && len(l.heap) > 0
}

func (l *LFUEvictor) SelectVictim(entries map[string]*cache.Entry) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	if len(l.heap) == 0 {
		return ""
	}
	
	for len(l.heap) > 0 {
		victim := l.heap[0]
		if _, exists := entries[victim.key]; exists {
			return victim.key
		}
		heap.Pop(&l.heap)
		delete(l.keyToNode, victim.key)
	}
	
	return ""
}

func (l *LFUEvictor) OnAccess(entry *cache.Entry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	if node, exists := l.keyToNode[entry.Key]; exists {
		node.frequency = entry.GetAccessCount()
		node.timestamp = time.Now()
		heap.Fix(&l.heap, node.index)
	}
}

func (l *LFUEvictor) OnAdd(entry *cache.Entry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	if node, exists := l.keyToNode[entry.Key]; exists {
		heap.Remove(&l.heap, node.index)
		delete(l.keyToNode, entry.Key)
	}
	
	node := &lfuNode{
		key:       entry.Key,
		frequency: entry.GetAccessCount(),
		timestamp: time.Now(),
	}
	
	heap.Push(&l.heap, node)
	l.keyToNode[entry.Key] = node
}

func (l *LFUEvictor) OnRemove(entry *cache.Entry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	if node, exists := l.keyToNode[entry.Key]; exists {
		if node.index >= 0 && node.index < len(l.heap) {
			heap.Remove(&l.heap, node.index)
		}
		delete(l.keyToNode, entry.Key)
	}
}

func (l *LFUEvictor) Name() string {
	return "LFU"
}