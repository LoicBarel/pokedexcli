package pokecache

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	mu         sync.RWMutex
	cacheEntry map[string]cacheEntry
}

type cacheEntry struct {
	createAt time.Time
	val      []byte
}

func NewCache() Cache {
	return Cache{
		cacheEntry: make(map[string]cacheEntry),
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cacheEntry[key] =
		cacheEntry{
			createAt: time.Now(),
			val:      val,
		}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if val := c.cacheEntry[key].val; val == nil {
		return nil, false
	}
	fmt.Printf("val = %v, createAt = %v", c.cacheEntry[key].val, c.cacheEntry[key].createAt)
	return c.cacheEntry[key].val, true
}
