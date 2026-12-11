package pokecache

import "fmt"

type Cache struct {
	data map[string][]byte
}

func NewCache() Cache {
	return Cache{
		data: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.data[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	if val := c.data[key]; val == nil {
		return nil, false
	}
	fmt.Println("data[key] = ", c.data[key])
	return c.data[key], true
}
