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

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/nchennoor/smart-cache/cache"
)

// HTTPServer handles HTTP API requests for the cache
// TODO: Add middleware for authentication and rate limiting
type HTTPServer struct {
	cache  *cache.Cache
	router *chi.Mux
	port   int
	// TODO: Add metrics collector for Prometheus
}

// SetRequest represents a cache set operation request
// TODO: Add validation tags for better input validation
type SetRequest struct {
	Key   string      `json:"key"`   // Required
	Value interface{} `json:"value"` // Required
	TTL   string      `json:"ttl,omitempty"` // Optional, format: "5m", "1h"
	Size  int64       `json:"size,omitempty"` // Optional, auto-calculated if not provided
}

// GetResponse represents a cache get operation response
type GetResponse struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
	Found bool        `json:"found"`
	// TODO: Add metadata like TTL remaining, access count
}

// StatsResponse provides cache statistics
// TODO: Add more detailed metrics (latency percentiles, etc.)
type StatsResponse struct {
	Hits        uint64  `json:"hits"`
	Misses      uint64  `json:"misses"`
	Sets        uint64  `json:"sets"`
	Deletes     uint64  `json:"deletes"`
	Evictions   uint64  `json:"evictions"`
	CurrentSize int64   `json:"current_size"`
	MaxSize     int64   `json:"max_size"`
	EntryCount  int     `json:"entry_count"`
	HitRate     float64 `json:"hit_rate"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func NewHTTPServer(c *cache.Cache, port int) *HTTPServer {
	s := &HTTPServer{
		cache: c,
		port:  port,
	}
	
	s.setupRoutes()
	return s
}

func (s *HTTPServer) setupRoutes() {
	r := chi.NewRouter()
	
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Timeout(60 * time.Second))
	
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/cache", s.handleSet)
		r.Get("/cache/{key}", s.handleGet)
		r.Delete("/cache/{key}", s.handleDelete)
		r.Get("/stats", s.handleStats)
		r.Delete("/cache", s.handleClear)
	})
	
	r.Get("/health", s.handleHealth)
	r.Get("/ready", s.handleReady)
	
	s.router = r
}

func (s *HTTPServer) Start() error {
	addr := fmt.Sprintf(":%d", s.port)
	return http.ListenAndServe(addr, s.router)
}

func (s *HTTPServer) handleSet(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")
	if contentType != "application/json" {
		s.sendError(w, http.StatusBadRequest, "Invalid Content-Type", "Content-Type must be application/json")
		return
	}
	
	var req SetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendError(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}
	
	if req.Key == "" {
		s.sendError(w, http.StatusBadRequest, "Missing key", "Key is required")
		return
	}
	
	size := req.Size
	if size == 0 {
		data, _ := json.Marshal(req.Value)
		size = int64(len(data))
	}
	
	var ttl time.Duration
	if req.TTL != "" {
		parsedTTL, err := time.ParseDuration(req.TTL)
		if err != nil {
			s.sendError(w, http.StatusBadRequest, "Invalid TTL", err.Error())
			return
		}
		if parsedTTL < 0 {
			s.sendError(w, http.StatusBadRequest, "Invalid TTL", "TTL cannot be negative")
			return
		}
		ttl = parsedTTL
	}
	
	var err error
	if ttl > 0 {
		err = s.cache.SetWithTTL(req.Key, req.Value, size, ttl)
	} else {
		err = s.cache.Set(req.Key, req.Value, size)
	}
	
	if err != nil {
		if err == cache.ErrCacheFull {
			s.sendError(w, http.StatusInsufficientStorage, "Cache full", err.Error())
		} else {
			s.sendError(w, http.StatusInternalServerError, "Failed to set value", err.Error())
		}
		return
	}
	
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"key":    req.Key,
	})
}

func (s *HTTPServer) handleGet(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if key == "" {
		s.sendError(w, http.StatusBadRequest, "Missing key", "Key is required")
		return
	}
	
	value, err := s.cache.Get(key)
	if err != nil {
		if err == cache.ErrKeyNotFound {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(GetResponse{
				Key:   key,
				Found: false,
			})
		} else {
			s.sendError(w, http.StatusInternalServerError, "Failed to get value", err.Error())
		}
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(GetResponse{
		Key:   key,
		Value: value,
		Found: true,
	})
}

func (s *HTTPServer) handleDelete(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if key == "" {
		s.sendError(w, http.StatusBadRequest, "Missing key", "Key is required")
		return
	}
	
	err := s.cache.Delete(key)
	if err != nil {
		if err == cache.ErrKeyNotFound {
			s.sendError(w, http.StatusNotFound, "Key not found", err.Error())
		} else {
			s.sendError(w, http.StatusInternalServerError, "Failed to delete key", err.Error())
		}
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}

func (s *HTTPServer) handleStats(w http.ResponseWriter, r *http.Request) {
	stats := s.cache.GetStats()
	
	var hitRate float64
	if stats.Hits+stats.Misses > 0 {
		hitRate = float64(stats.Hits) / float64(stats.Hits+stats.Misses)
	}
	
	response := StatsResponse{
		Hits:        stats.Hits,
		Misses:      stats.Misses,
		Sets:        stats.Sets,
		Deletes:     stats.Deletes,
		Evictions:   stats.Evictions,
		CurrentSize: stats.CurrentSize,
		MaxSize:     stats.MaxSize,
		EntryCount:  stats.EntryCount,
		HitRate:     hitRate,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *HTTPServer) handleClear(w http.ResponseWriter, r *http.Request) {
	confirm := r.URL.Query().Get("confirm")
	if confirm != "true" {
		s.sendError(w, http.StatusBadRequest, "Confirmation required", "Add ?confirm=true to clear cache")
		return
	}
	
	s.cache.Clear()
	w.WriteHeader(http.StatusNoContent)
}

func (s *HTTPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
	})
}

func (s *HTTPServer) handleReady(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ready",
	})
}

func (s *HTTPServer) sendError(w http.ResponseWriter, code int, error, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(ErrorResponse{
		Error:   error,
		Message: message,
	})
}