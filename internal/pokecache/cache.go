package pokecache

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	mu              sync.RWMutex
	cacheEntry      map[string]cacheEntry
	retentionPeriod time.Duration
}

type cacheEntry struct {
	createAt time.Time
	val      []byte
}

func NewCache() Cache {
	return Cache{
		cacheEntry:      make(map[string]cacheEntry),
		retentionPeriod: 5 * time.Second,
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

func (c *Cache) ReapLoop() {
	ticker := time.NewTicker(c.retentionPeriod)
	quit := make(chan struct{})

	for {
		select {
		case now := <-ticker.C:
			for index, value := range c.cacheEntry {
				fmt.Printf("\n\nindex: %v\n", index)
				fmt.Printf("now: %v\n", now)
				recordDate := value.createAt
				fmt.Printf("recordDate: %v\n", recordDate)
				diff := now.Sub(recordDate)
				fmt.Printf("diff: %v\n", diff)
				if diff > c.retentionPeriod {
					delete(c.cacheEntry, index)
					fmt.Printf("cacheEntry: %v", c.cacheEntry)
				}
			}
			return
		case <-quit:
			return
		}
	}
}
