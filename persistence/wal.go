package persistence

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
	
	"github.com/nchennoor/smart-cache/cache"
)

type WALOperation struct {
	Op        string          `json:"op"`
	Key       string          `json:"key"`
	Entry     *SerializedEntry `json:"entry,omitempty"`
	Timestamp time.Time       `json:"timestamp"`
}

type WAL struct {
	path     string
	file     *os.File
	encoder  *json.Encoder
	mu       sync.Mutex
	rotateAt int64
	size     int64
}

const (
	OpSet    = "SET"
	OpDelete = "DELETE"
	MaxWALSize = 100 * 1024 * 1024
)

func NewWAL(path string) (*WAL, error) {
	if err := os.MkdirAll(path, 0755); err != nil {
		return nil, err
	}
	
	walPath := filepath.Join(path, "wal.log")
	file, err := os.OpenFile(walPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	
	stat, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	
	wal := &WAL{
		path:     path,
		file:     file,
		encoder:  json.NewEncoder(file),
		rotateAt: MaxWALSize,
		size:     stat.Size(),
	}
	
	return wal, nil
}

func (w *WAL) LogWrite(key string, entry *cache.Entry) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	op := WALOperation{
		Op:        OpSet,
		Key:       key,
		Entry:     entryToSerialized(entry),
		Timestamp: time.Now(),
	}
	
	data, err := json.Marshal(op)
	if err != nil {
		return err
	}
	
	if err := w.encoder.Encode(op); err != nil {
		return err
	}
	
	w.size += int64(len(data)) + 1
	
	if w.size >= w.rotateAt {
		return w.rotateInternal()
	}
	
	return w.file.Sync()
}

func (w *WAL) LogDelete(key string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	op := WALOperation{
		Op:        OpDelete,
		Key:       key,
		Timestamp: time.Now(),
	}
	
	data, err := json.Marshal(op)
	if err != nil {
		return err
	}
	
	if err := w.encoder.Encode(op); err != nil {
		return err
	}
	
	w.size += int64(len(data)) + 1
	
	if w.size >= w.rotateAt {
		return w.rotateInternal()
	}
	
	return w.file.Sync()
}

func (w *WAL) Replay() (map[string]*cache.Entry, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	entries := make(map[string]*cache.Entry)
	
	walPath := filepath.Join(w.path, "wal.log")
	file, err := os.Open(walPath)
	if err != nil {
		if os.IsNotExist(err) {
			return entries, nil
		}
		return nil, err
	}
	defer file.Close()
	
	decoder := json.NewDecoder(bufio.NewReader(file))
	for {
		var op WALOperation
		if err := decoder.Decode(&op); err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		
		switch op.Op {
		case OpSet:
			if op.Entry != nil {
				entries[op.Key] = serializedToEntry(op.Entry)
			}
		case OpDelete:
			entries[op.Key] = nil
		}
	}
	
	return entries, nil
}

func (w *WAL) Rotate() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	return w.rotateInternal()
}

func (w *WAL) rotateInternal() error {
	if err := w.file.Close(); err != nil {
		return err
	}
	
	timestamp := time.Now().Unix()
	oldPath := filepath.Join(w.path, "wal.log")
	archivePath := filepath.Join(w.path, fmt.Sprintf("wal-%d.log", timestamp))
	
	if err := os.Rename(oldPath, archivePath); err != nil {
		return err
	}
	
	file, err := os.OpenFile(oldPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	
	w.file = file
	w.encoder = json.NewEncoder(file)
	w.size = 0
	
	go w.cleanOldLogs()
	
	return nil
}

func (w *WAL) cleanOldLogs() {
	files, err := filepath.Glob(filepath.Join(w.path, "wal-*.log"))
	if err != nil {
		return
	}
	
	if len(files) > 3 {
		for i := 0; i < len(files)-3; i++ {
			os.Remove(files[i])
		}
	}
}

func (w *WAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	return w.file.Close()
}

func entryToSerialized(entry *cache.Entry) *SerializedEntry {
	return &SerializedEntry{
		Key:          entry.Key,
		Value:        entry.Value,
		Size:         entry.Size,
		CreatedAt:    entry.CreatedAt,
		LastAccessed: entry.LastAccessed,
		AccessCount:  entry.AccessCount,
		TTL:          entry.TTL,
		ExpiresAt:    entry.ExpiresAt,
		Persistent:   true,
	}
}

func serializedToEntry(se *SerializedEntry) *cache.Entry {
	return &cache.Entry{
		Key:          se.Key,
		Value:        se.Value,
		Size:         se.Size,
		CreatedAt:    se.CreatedAt,
		LastAccessed: se.LastAccessed,
		AccessCount:  se.AccessCount,
		TTL:          se.TTL,
		ExpiresAt:    se.ExpiresAt,
	}
}