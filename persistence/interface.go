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

package persistence

import (
	"time"
	
	"github.com/nchennoor/smart-cache/cache"
)

// Persistence defines the interface for cache persistence backends
// Implementations include BoltDB and BadgerDB
type Persistence interface {
	Save(key string, entry *cache.Entry) error         // Save single entry
	Delete(key string) error                          // Delete single entry  
	LoadAll() (map[string]*cache.Entry, error)        // Load all entries on startup
	Flush() error                                      // Force flush to disk
	Close() error                                      // Clean shutdown
	// TODO: Add batch operations for better performance
}

// Manager coordinates persistence operations with WAL support
// TODO: Add metrics for persistence operations
type Manager struct {
	backend         Persistence     // Underlying storage backend
	wal             *WAL           // Write-ahead log for crash recovery
	snapshotPath    string         // Path for snapshots
	snapshotInterval time.Duration // How often to take snapshots
	stopChan        chan struct{}  // Signal to stop background operations
	flushOnShutdown bool          // Whether to flush on shutdown
	// FIXME: Add compression support for snapshots
}

// Config holds persistence configuration
// TODO: Add encryption options for data at rest
type Config struct {
	Backend          string
	Path             string
	SnapshotInterval time.Duration
	WALEnabled       bool
	FlushOnShutdown  bool
	PersistMetadata  bool
}

type SerializedEntry struct {
	Key          string        `json:"key"`
	Value        interface{}   `json:"value"`
	Size         int64         `json:"size"`
	CreatedAt    time.Time     `json:"created_at"`
	LastAccessed time.Time     `json:"last_accessed"`
	AccessCount  uint64        `json:"access_count"`
	TTL          time.Duration `json:"ttl"`
	ExpiresAt    time.Time     `json:"expires_at"`
	Persistent   bool          `json:"persistent"`
}

func NewManager(config Config) (*Manager, error) {
	var backend Persistence
	var err error
	
	switch config.Backend {
	case "bolt":
		backend, err = NewBoltBackend(config.Path)
	case "badger":
		backend, err = NewBadgerBackend(config.Path)
	default:
		backend, err = NewBoltBackend(config.Path)
	}
	
	if err != nil {
		return nil, err
	}
	
	manager := &Manager{
		backend:          backend,
		snapshotPath:     config.Path,
		snapshotInterval: config.SnapshotInterval,
		stopChan:         make(chan struct{}),
		flushOnShutdown:  config.FlushOnShutdown,
	}
	
	if config.WALEnabled {
		manager.wal, err = NewWAL(config.Path + "/wal")
		if err != nil {
			backend.Close()
			return nil, err
		}
	}
	
	if config.SnapshotInterval > 0 {
		go manager.snapshotLoop()
	}
	
	return manager, nil
}

func (m *Manager) Save(key string, entry *cache.Entry) error {
	if m.wal != nil {
		if err := m.wal.LogWrite(key, entry); err != nil {
			return err
		}
	}
	
	return m.backend.Save(key, entry)
}

func (m *Manager) Delete(key string) error {
	if m.wal != nil {
		if err := m.wal.LogDelete(key); err != nil {
			return err
		}
	}
	
	return m.backend.Delete(key)
}

func (m *Manager) LoadAll() (map[string]*cache.Entry, error) {
	entries, err := m.backend.LoadAll()
	if err != nil {
		return nil, err
	}
	
	if m.wal != nil {
		walEntries, err := m.wal.Replay()
		if err != nil {
			return entries, err
		}
		
		for key, entry := range walEntries {
			if entry == nil {
				delete(entries, key)
			} else {
				entries[key] = entry
			}
		}
	}
	
	return entries, nil
}

func (m *Manager) Snapshot() error {
	if err := m.backend.Flush(); err != nil {
		return err
	}
	
	if m.wal != nil {
		return m.wal.Rotate()
	}
	
	return nil
}

func (m *Manager) snapshotLoop() {
	ticker := time.NewTicker(m.snapshotInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			if err := m.Snapshot(); err != nil {
				
			}
		case <-m.stopChan:
			return
		}
	}
}

func (m *Manager) Close() error {
	close(m.stopChan)
	
	if m.flushOnShutdown {
		if err := m.Snapshot(); err != nil {
			return err
		}
	}
	
	if m.wal != nil {
		if err := m.wal.Close(); err != nil {
			return err
		}
	}
	
	return m.backend.Close()
}