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
	"fmt"
	"sync"
	"testing"
	"time"
)

// TestCacheBasicOperations tests fundamental cache operations
// TODO: Add more edge cases for boundary conditions
func TestCacheBasicOperations(t *testing.T) {
	c := New(Options{
		MaxSize: 1024, // Small size for testing
	})
	defer c.Close()

	t.Run("Set and Get", func(t *testing.T) {
		// Basic set operation
		// FIXME: Should validate size calculation
		err := c.Set("key1", "value1", 10)
		if err != nil {
			t.Fatalf("Failed to set key1: %v", err)
		}

		val, err := c.Get("key1")
		if err != nil {
			t.Fatalf("Failed to get key1: %v", err)
		}

		if val != "value1" {
			t.Errorf("Expected value1, got %v", val)
		}
	})

	t.Run("Get NonExistent Key", func(t *testing.T) {
		_, err := c.Get("nonexistent")
		if err != ErrKeyNotFound {
			t.Errorf("Expected ErrKeyNotFound, got %v", err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		err := c.Set("key2", "value2", 10)
		if err != nil {
			t.Fatalf("Failed to set key2: %v", err)
		}

		err = c.Delete("key2")
		if err != nil {
			t.Fatalf("Failed to delete key2: %v", err)
		}

		_, err = c.Get("key2")
		if err != ErrKeyNotFound {
			t.Errorf("Expected key2 to be deleted")
		}
	})

	t.Run("Delete NonExistent Key", func(t *testing.T) {
		err := c.Delete("nonexistent")
		if err != ErrKeyNotFound {
			t.Errorf("Expected ErrKeyNotFound, got %v", err)
		}
	})
}

func TestCacheTTL(t *testing.T) {
	c := New(Options{
		MaxSize:    1024,
		GCInterval: 100 * time.Millisecond,
	})
	defer c.Close()

	err := c.SetWithTTL("ttl_key", "ttl_value", 10, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("Failed to set ttl_key: %v", err)
	}

	val, err := c.Get("ttl_key")
	if err != nil {
		t.Fatalf("Failed to get ttl_key: %v", err)
	}
	if val != "ttl_value" {
		t.Errorf("Expected ttl_value, got %v", val)
	}

	time.Sleep(300 * time.Millisecond)

	_, err = c.Get("ttl_key")
	if err != ErrKeyNotFound {
		t.Errorf("Expected ttl_key to be expired, got %v", err)
	}
}

func TestCacheMaxSize(t *testing.T) {
	c := New(Options{
		MaxSize: 100,
	})
	defer c.Close()

	err := c.Set("key1", "value1", 50)
	if err != nil {
		t.Fatalf("Failed to set key1: %v", err)
	}

	err = c.Set("key2", "value2", 50)
	if err != nil {
		t.Fatalf("Failed to set key2: %v", err)
	}

	err = c.Set("key3", "value3", 50)
	if err != ErrCacheFull {
		t.Errorf("Expected ErrCacheFull, got %v", err)
	}
}

func TestCacheStats(t *testing.T) {
	c := New(Options{
		MaxSize: 1024,
	})
	defer c.Close()

	c.Set("key1", "value1", 10)
	c.Get("key1")
	c.Get("key2")
	c.Delete("key1")

	stats := c.GetStats()

	if stats.Sets != 1 {
		t.Errorf("Expected 1 set, got %d", stats.Sets)
	}
	if stats.Hits != 1 {
		t.Errorf("Expected 1 hit, got %d", stats.Hits)
	}
	if stats.Misses != 1 {
		t.Errorf("Expected 1 miss, got %d", stats.Misses)
	}
	if stats.Deletes != 1 {
		t.Errorf("Expected 1 delete, got %d", stats.Deletes)
	}
}

func TestCacheConcurrency(t *testing.T) {
	c := New(Options{
		MaxSize: 10240,
	})
	defer c.Close()

	var wg sync.WaitGroup
	numGoroutines := 100
	numOperations := 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				key := fmt.Sprintf("key_%d_%d", id, j)
				value := fmt.Sprintf("value_%d_%d", id, j)
				
				c.Set(key, value, 10)
				
				if j%2 == 0 {
					c.Get(key)
				}
				
				if j%3 == 0 {
					c.Delete(key)
				}
			}
		}(i)
	}

	wg.Wait()

	stats := c.GetStats()
	if stats.Sets == 0 {
		t.Error("Expected some sets in concurrent test")
	}
}

func TestCacheClear(t *testing.T) {
	c := New(Options{
		MaxSize: 1024,
	})
	defer c.Close()

	c.Set("key1", "value1", 10)
	c.Set("key2", "value2", 10)
	c.Set("key3", "value3", 10)

	c.Clear()

	stats := c.GetStats()
	if stats.EntryCount != 0 {
		t.Errorf("Expected 0 entries after clear, got %d", stats.EntryCount)
	}
	if stats.CurrentSize != 0 {
		t.Errorf("Expected 0 current size after clear, got %d", stats.CurrentSize)
	}

	_, err := c.Get("key1")
	if err != ErrKeyNotFound {
		t.Errorf("Expected key1 to be cleared")
	}
}

func BenchmarkCacheSet(b *testing.B) {
	c := New(Options{
		MaxSize: 1024 * 1024,
	})
	defer c.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key_%d", i)
		c.Set(key, "value", 10)
	}
}

func BenchmarkCacheGet(b *testing.B) {
	c := New(Options{
		MaxSize: 1024 * 1024,
	})
	defer c.Close()

	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("key_%d", i)
		c.Set(key, "value", 10)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key_%d", i%1000)
		c.Get(key)
	}
}

func BenchmarkCacheConcurrentSetGet(b *testing.B) {
	c := New(Options{
		MaxSize: 1024 * 1024,
	})
	defer c.Close()

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := fmt.Sprintf("key_%d", i)
			if i%2 == 0 {
				c.Set(key, "value", 10)
			} else {
				c.Get(key)
			}
			i++
		}
	})
}