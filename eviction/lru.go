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
	"container/list"
	"sync"
	
	"github.com/nchennoor/smart-cache/cache"
)

// LRUEvictor implements Least Recently Used eviction policy
// It maintains a doubly-linked list to track access order
type LRUEvictor struct {
	accessList *list.List                 // Doubly-linked list for O(1) operations
	keyToNode  map[string]*list.Element   // Quick lookup map
	mu         sync.Mutex                 // TODO: Consider RWMutex for better read performance
}

// lruNode stores the key in the linked list
// TODO: Add timestamp for debugging and monitoring
type lruNode struct {
	key string
}

// NewLRUEvictor creates a new LRU eviction policy
func NewLRUEvictor() *LRUEvictor {
	return &LRUEvictor{
		accessList: list.New(),
		keyToNode:  make(map[string]*list.Element),
	}
}

// ShouldEvict returns true if eviction is needed
// FIXME: Should consider a buffer threshold to avoid constant evictions
func (l *LRUEvictor) ShouldEvict(currentSize, maxSize int64) bool {
	return currentSize > maxSize && l.accessList.Len() > 0
}

// SelectVictim selects the least recently used entry for eviction
// Returns empty string if no victim available
func (l *LRUEvictor) SelectVictim(entries map[string]*cache.Entry) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	// TODO: Consider evicting multiple entries at once for efficiency
	if l.accessList.Len() == 0 {
		return ""
	}
	
	back := l.accessList.Back()
	if back == nil {
		return ""
	}
	
	node := back.Value.(*lruNode)
	return node.key
}

func (l *LRUEvictor) OnAccess(entry *cache.Entry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	if elem, exists := l.keyToNode[entry.Key]; exists {
		l.accessList.MoveToFront(elem)
	}
}

func (l *LRUEvictor) OnAdd(entry *cache.Entry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	if elem, exists := l.keyToNode[entry.Key]; exists {
		l.accessList.Remove(elem)
		delete(l.keyToNode, entry.Key)
	}
	
	node := &lruNode{key: entry.Key}
	elem := l.accessList.PushFront(node)
	l.keyToNode[entry.Key] = elem
}

func (l *LRUEvictor) OnRemove(entry *cache.Entry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	if elem, exists := l.keyToNode[entry.Key]; exists {
		l.accessList.Remove(elem)
		delete(l.keyToNode, entry.Key)
	}
}

func (l *LRUEvictor) Name() string {
	return "LRU"
}