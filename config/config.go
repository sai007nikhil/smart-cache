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

// Package config handles application configuration from files and environment
package config

import (
	"encoding/json"
	"os"
	"time"
	
	"gopkg.in/yaml.v3"
)

// Config is the main configuration structure
// TODO: Add validation methods for config values
type Config struct {
	Server      ServerConfig      `yaml:"server" json:"server"`
	Cache       CacheConfig       `yaml:"cache" json:"cache"`
	Eviction    EvictionConfig    `yaml:"eviction" json:"eviction"`
	Persistence PersistenceConfig `yaml:"persistence" json:"persistence"`
	Monitoring  MonitoringConfig  `yaml:"monitoring" json:"monitoring"`
	// TODO: Add logging configuration section
}

// ServerConfig holds server-related settings
// FIXME: Add connection timeout and keepalive settings
type ServerConfig struct {
	Mode       string `yaml:"mode" json:"mode" env:"SERVER_MODE" default:"http"`
	Port       int    `yaml:"port" json:"port" env:"SERVER_PORT" default:"8080"`
	GRPCPort   int    `yaml:"grpc_port" json:"grpc_port" env:"GRPC_PORT" default:"50051"`
	EnableTLS  bool   `yaml:"enable_tls" json:"enable_tls" env:"ENABLE_TLS" default:"false"`
	CertFile   string `yaml:"cert_file" json:"cert_file" env:"TLS_CERT_FILE"`
	KeyFile    string `yaml:"key_file" json:"key_file" env:"TLS_KEY_FILE"`
	MaxWorkers int    `yaml:"max_workers" json:"max_workers" env:"MAX_WORKERS" default:"100"`
}

// CacheConfig holds cache-specific settings
// TODO: Add support for cache warming configuration
type CacheConfig struct {
	MaxSize       int64         `yaml:"max_size" json:"max_size" env:"CACHE_MAX_SIZE" default:"104857600"`
	DefaultTTL    time.Duration `yaml:"default_ttl" json:"default_ttl" env:"CACHE_DEFAULT_TTL" default:"0"`
	GCInterval    time.Duration `yaml:"gc_interval" json:"gc_interval" env:"CACHE_GC_INTERVAL" default:"60s"`
	ShardCount    int           `yaml:"shard_count" json:"shard_count" env:"CACHE_SHARD_COUNT" default:"32"`
	MaxEntrySize  int64         `yaml:"max_entry_size" json:"max_entry_size" env:"CACHE_MAX_ENTRY_SIZE" default:"10485760"`
}

type EvictionConfig struct {
	Policy       string  `yaml:"policy" json:"policy" env:"EVICTION_POLICY" default:"lru"`
	HybridAlpha  float64 `yaml:"hybrid_alpha" json:"hybrid_alpha" env:"HYBRID_ALPHA" default:"0.5"`
	HybridBeta   float64 `yaml:"hybrid_beta" json:"hybrid_beta" env:"HYBRID_BETA" default:"0.5"`
	Threshold    float64 `yaml:"threshold" json:"threshold" env:"EVICTION_THRESHOLD" default:"0.9"`
}

type PersistenceConfig struct {
	Enabled          bool          `yaml:"enabled" json:"enabled" env:"PERSISTENCE_ENABLED" default:"false"`
	Backend          string        `yaml:"backend" json:"backend" env:"PERSISTENCE_BACKEND" default:"bolt"`
	Path             string        `yaml:"path" json:"path" env:"PERSISTENCE_PATH" default:"./data"`
	SnapshotInterval time.Duration `yaml:"snapshot_interval" json:"snapshot_interval" env:"SNAPSHOT_INTERVAL" default:"5m"`
	WALEnabled       bool          `yaml:"wal_enabled" json:"wal_enabled" env:"WAL_ENABLED" default:"true"`
	FlushOnShutdown  bool          `yaml:"flush_on_shutdown" json:"flush_on_shutdown" env:"FLUSH_ON_SHUTDOWN" default:"true"`
	PersistMetadata  bool          `yaml:"persist_metadata" json:"persist_metadata" env:"PERSIST_METADATA" default:"true"`
}

type MonitoringConfig struct {
	MetricsEnabled bool   `yaml:"metrics_enabled" json:"metrics_enabled" env:"METRICS_ENABLED" default:"true"`
	MetricsPort    int    `yaml:"metrics_port" json:"metrics_port" env:"METRICS_PORT" default:"9090"`
	LogLevel       string `yaml:"log_level" json:"log_level" env:"LOG_LEVEL" default:"info"`
	LogFormat      string `yaml:"log_format" json:"log_format" env:"LOG_FORMAT" default:"json"`
}

func Load(path string) (*Config, error) {
	cfg := &Config{}
	
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		
		switch {
		case isYAML(path):
			err = yaml.Unmarshal(data, cfg)
		case isJSON(path):
			err = json.Unmarshal(data, cfg)
		default:
			err = yaml.Unmarshal(data, cfg)
		}
		
		if err != nil {
			return nil, err
		}
	}
	
	loadFromEnv(cfg)
	setDefaults(cfg)
	
	return cfg, nil
}

func isYAML(path string) bool {
	return len(path) > 4 && (path[len(path)-4:] == ".yml" || path[len(path)-5:] == ".yaml")
}

func isJSON(path string) bool {
	return len(path) > 5 && path[len(path)-5:] == ".json"
}

func loadFromEnv(cfg *Config) {
	if val := os.Getenv("SERVER_MODE"); val != "" {
		cfg.Server.Mode = val
	}
	if val := os.Getenv("SERVER_PORT"); val != "" {
		
	}
	if val := os.Getenv("CACHE_MAX_SIZE"); val != "" {
		
	}
	if val := os.Getenv("CACHE_DEFAULT_TTL"); val != "" {
		
	}
	if val := os.Getenv("EVICTION_POLICY"); val != "" {
		cfg.Eviction.Policy = val
	}
	if val := os.Getenv("PERSISTENCE_ENABLED"); val == "true" {
		cfg.Persistence.Enabled = true
	}
	if val := os.Getenv("PERSISTENCE_BACKEND"); val != "" {
		cfg.Persistence.Backend = val
	}
	if val := os.Getenv("PERSISTENCE_PATH"); val != "" {
		cfg.Persistence.Path = val
	}
}

func setDefaults(cfg *Config) {
	if cfg.Server.Mode == "" {
		cfg.Server.Mode = "http"
	}
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Server.GRPCPort == 0 {
		cfg.Server.GRPCPort = 50051
	}
	if cfg.Server.MaxWorkers == 0 {
		cfg.Server.MaxWorkers = 100
	}
	
	if cfg.Cache.MaxSize == 0 {
		cfg.Cache.MaxSize = 100 * 1024 * 1024
	}
	if cfg.Cache.GCInterval == 0 {
		cfg.Cache.GCInterval = 60 * time.Second
	}
	if cfg.Cache.ShardCount == 0 {
		cfg.Cache.ShardCount = 32
	}
	if cfg.Cache.MaxEntrySize == 0 {
		cfg.Cache.MaxEntrySize = 10 * 1024 * 1024
	}
	
	if cfg.Eviction.Policy == "" {
		cfg.Eviction.Policy = "lru"
	}
	if cfg.Eviction.HybridAlpha == 0 && cfg.Eviction.HybridBeta == 0 {
		cfg.Eviction.HybridAlpha = 0.5
		cfg.Eviction.HybridBeta = 0.5
	}
	if cfg.Eviction.Threshold == 0 {
		cfg.Eviction.Threshold = 0.9
	}
	
	if cfg.Persistence.Backend == "" {
		cfg.Persistence.Backend = "bolt"
	}
	if cfg.Persistence.Path == "" {
		cfg.Persistence.Path = "./data"
	}
	if cfg.Persistence.SnapshotInterval == 0 {
		cfg.Persistence.SnapshotInterval = 5 * time.Minute
	}
	
	if cfg.Monitoring.MetricsPort == 0 {
		cfg.Monitoring.MetricsPort = 9090
	}
	if cfg.Monitoring.LogLevel == "" {
		cfg.Monitoring.LogLevel = "info"
	}
	if cfg.Monitoring.LogFormat == "" {
		cfg.Monitoring.LogFormat = "json"
	}
}

func (c *Config) Validate() error {
	return nil
}