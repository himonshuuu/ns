package storage

import (
	"encoding/json"
	"time"
)

type cacheEntry struct {
	Data      []byte `json:"data"`
	ExpiresAt int64  `json:"expires_at"`
}

type Cache struct {
	db *DB
}

func NewCache(db *DB) *Cache {
	return &Cache{db: db}
}

func (c *Cache) Set(key string, data []byte, ttl uint32) error {
	entry := cacheEntry{
		Data:      data,
		ExpiresAt: time.Now().Unix() + int64(ttl),
	}
	encoded, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	return c.db.Put([]byte("cache:"+key), encoded)
}

func (c *Cache) Get(key string) ([]byte, error) {
	data, err := c.db.Get([]byte("cache:" + key))
	if err == ErrNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entry cacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, err
	}
	if time.Now().Unix() > entry.ExpiresAt {
		c.db.Delete([]byte("cache:" + key))
		return nil, nil
	}
	return entry.Data, nil
}

func (c *Cache) Delete(key string) error {
	return c.db.Delete([]byte("cache:" + key))
}

func (c *Cache) Purge() error {
	keys := c.db.Keys("cache:")
	for _, k := range keys {
		if err := c.db.Delete([]byte(k)); err != nil {
			return err
		}
	}
	return nil
}
