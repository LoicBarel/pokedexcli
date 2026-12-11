package pokecache

import "fmt"

type Cache struct {
	Data map[string][]byte
}

func NewCache() Cache {
	return Cache{
		Data: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.Data[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	if val := c.Data[key]; val == nil {
		return nil, false
	}
	fmt.Println("data[key] = ", c.Data[key])
	return c.Data[key], true
}
