package persistence

import (
	"encoding/json"
	"path/filepath"
	
	"github.com/dgraph-io/badger/v4"
	"github.com/nchennoor/smart-cache/cache"
)

type BadgerBackend struct {
	db   *badger.DB
	path string
}

func NewBadgerBackend(path string) (*BadgerBackend, error) {
	dbPath := filepath.Join(path, "badger")
	opts := badger.DefaultOptions(dbPath)
	opts.Logger = nil
	
	db, err := badger.Open(opts)
	if err != nil {
		return nil, err
	}
	
	return &BadgerBackend{
		db:   db,
		path: path,
	}, nil
}

func (b *BadgerBackend) Save(key string, entry *cache.Entry) error {
	return b.db.Update(func(txn *badger.Txn) error {
		serialized := entryToSerialized(entry)
		data, err := json.Marshal(serialized)
		if err != nil {
			return err
		}
		
		e := badger.NewEntry([]byte(key), data)
		if entry.TTL > 0 {
			e.WithTTL(entry.TTL)
		}
		
		return txn.SetEntry(e)
	})
}

func (b *BadgerBackend) Delete(key string) error {
	return b.db.Update(func(txn *badger.Txn) error {
		return txn.Delete([]byte(key))
	})
}

func (b *BadgerBackend) LoadAll() (map[string]*cache.Entry, error) {
	entries := make(map[string]*cache.Entry)
	
	err := b.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.PrefetchSize = 10
		it := txn.NewIterator(opts)
		defer it.Close()
		
		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			key := string(item.Key())
			
			err := item.Value(func(val []byte) error {
				var serialized SerializedEntry
				if err := json.Unmarshal(val, &serialized); err != nil {
					return err
				}
				
				entry := serializedToEntry(&serialized)
				if !entry.IsExpired() {
					entries[key] = entry
				}
				
				return nil
			})
			
			if err != nil {
				return err
			}
		}
		
		return nil
	})
	
	return entries, err
}

func (b *BadgerBackend) Flush() error {
	return b.db.Sync()
}

func (b *BadgerBackend) Close() error {
	return b.db.Close()
}