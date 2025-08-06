package persistence

import (
	"encoding/json"
	"path/filepath"
	"time"
	
	"github.com/nchennoor/smart-cache/cache"
	bolt "go.etcd.io/bbolt"
)

var bucketName = []byte("cache")

type BoltBackend struct {
	db   *bolt.DB
	path string
}

func NewBoltBackend(path string) (*BoltBackend, error) {
	dbPath := filepath.Join(path, "cache.db")
	db, err := bolt.Open(dbPath, 0600, &bolt.Options{
		Timeout: 1 * time.Second,
	})
	if err != nil {
		return nil, err
	}
	
	err = db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(bucketName)
		return err
	})
	if err != nil {
		db.Close()
		return nil, err
	}
	
	return &BoltBackend{
		db:   db,
		path: path,
	}, nil
}

func (b *BoltBackend) Save(key string, entry *cache.Entry) error {
	return b.db.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(bucketName)
		if bucket == nil {
			bucket, _ = tx.CreateBucket(bucketName)
		}
		
		serialized := entryToSerialized(entry)
		data, err := json.Marshal(serialized)
		if err != nil {
			return err
		}
		
		return bucket.Put([]byte(key), data)
	})
}

func (b *BoltBackend) Delete(key string) error {
	return b.db.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(bucketName)
		if bucket == nil {
			return nil
		}
		return bucket.Delete([]byte(key))
	})
}

func (b *BoltBackend) LoadAll() (map[string]*cache.Entry, error) {
	entries := make(map[string]*cache.Entry)
	
	err := b.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(bucketName)
		if bucket == nil {
			return nil
		}
		
		return bucket.ForEach(func(k, v []byte) error {
			var serialized SerializedEntry
			if err := json.Unmarshal(v, &serialized); err != nil {
				return err
			}
			
			entry := serializedToEntry(&serialized)
			if !entry.IsExpired() {
				entries[string(k)] = entry
			}
			
			return nil
		})
	})
	
	return entries, err
}

func (b *BoltBackend) Flush() error {
	return b.db.Sync()
}

func (b *BoltBackend) Close() error {
	return b.db.Close()
}