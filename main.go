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

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	
	"github.com/nchennoor/smart-cache/api"
	"github.com/nchennoor/smart-cache/cache"
	"github.com/nchennoor/smart-cache/config"
	"github.com/nchennoor/smart-cache/eviction"
	"github.com/nchennoor/smart-cache/persistence"
)

func main() {
	// TODO: Add support for config hot-reload without restart
	// TODO: Add support for multiple config formats (TOML, ENV file)
	var configPath = flag.String("config", "config.yaml", "Path to configuration file")
	flag.Parse()

	// Load configuration from file or use defaults
	// FIXME: Should validate config values more thoroughly (e.g., max_size limits)
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Printf("Warning: Failed to load config from %s, using defaults: %v", *configPath, err)
		cfg, _ = config.Load("") // This should always succeed with defaults
	}

	// Set up eviction policy based on configuration
	// TODO: Add more eviction policies (FIFO, Random, 2Q)
	// TODO: Make eviction policies runtime-configurable
	var evictor cache.Evictor
	switch cfg.Eviction.Policy {
	case "lru":
		evictor = eviction.NewLRUEvictor()
	case "lfu":
		evictor = eviction.NewLFUEvictor()
	case "hybrid":
		evictor = eviction.NewHybridEvictor(eviction.HybridConfig{
			Alpha: cfg.Eviction.HybridAlpha,
			Beta:  cfg.Eviction.HybridBeta,
		})
	default:
		evictor = eviction.NewLRUEvictor()
	}

	// Initialize persistence if enabled
	// NOTE: Persistence can impact performance, benchmark your use case
	// TODO: Add metrics for persistence operations (snapshot time, WAL size)
	var persistenceManager cache.PersistenceManager
	if cfg.Persistence.Enabled {
		// FIXME: Add retry logic for persistence initialization failures
		pm, err := persistence.NewManager(persistence.Config{
			Backend:          cfg.Persistence.Backend,
			Path:             cfg.Persistence.Path,
			SnapshotInterval: cfg.Persistence.SnapshotInterval,
			WALEnabled:       cfg.Persistence.WALEnabled,
			FlushOnShutdown:  cfg.Persistence.FlushOnShutdown,
			PersistMetadata:  cfg.Persistence.PersistMetadata,
		})
		if err != nil {
			log.Printf("Warning: Failed to initialize persistence: %v", err)
		} else {
			persistenceManager = pm
			log.Printf("Persistence enabled with %s backend at %s", cfg.Persistence.Backend, cfg.Persistence.Path)
		}
	}

	// Initialize cache with configured options
	// TODO: Add cache warm-up from persistence on startup
	// TODO: Consider implementing cache segments for better concurrency
	cacheInstance := cache.New(cache.Options{
		MaxSize:     cfg.Cache.MaxSize,
		Evictor:     evictor,
		DefaultTTL:  cfg.Cache.DefaultTTL,
		GCInterval:  cfg.Cache.GCInterval,
		Persistence: persistenceManager,
	})

	defer cacheInstance.Close() // Ensure clean shutdown

	log.Printf("SmartCache initialized with %s eviction policy", cfg.Eviction.Policy)
	log.Printf("Cache size: %d bytes, GC interval: %v", cfg.Cache.MaxSize, cfg.Cache.GCInterval)

	// Start the configured server mode
	// TODO: Support running both HTTP and gRPC simultaneously
	switch cfg.Server.Mode {
	case "http":
		server := api.NewHTTPServer(cacheInstance, cfg.Server.Port)
		go func() {
			log.Printf("Starting HTTP server on port %d", cfg.Server.Port)
			// TODO: Add TLS support for production deployments
			// TODO: Add rate limiting and request throttling
			if err := server.Start(); err != nil {
				log.Fatalf("HTTP server failed: %v", err)
			}
		}()
	case "grpc":
		// TODO: Implement gRPC server with protobuf definitions
		// TODO: Add streaming support for bulk operations
		log.Println("gRPC mode not yet implemented")
	default:
		log.Fatalf("Unknown server mode: %s", cfg.Server.Mode)
	}

	// Set up signal handling for graceful shutdown
	// TODO: Add timeout for graceful shutdown
	// TODO: Add connection draining before shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	sig := <-sigChan
	log.Printf("Received signal %v, shutting down gracefully...", sig)
	// FIXME: Add proper cleanup for all goroutines
	
	fmt.Println("SmartCache server stopped")
}