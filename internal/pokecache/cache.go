package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	data      []byte
}

type Cache struct {
	mu   sync.Mutex
	data map[string]cacheEntry
}

func NewCache(interval time.Duration) *Cache {
	var cache = &Cache{
		data: map[string]cacheEntry{},
	}

	go cache.reapLoop(interval)

	return cache
}

func (c *Cache) Add(key string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.data[key]; !ok {
		c.data[key] = cacheEntry{}
	}

	c.data[key] = cacheEntry{
		createdAt: time.Now(),
		data:      data,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	data, ok := c.data[key]
	if !ok {
		return nil, false
	}

	return data.data, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	timer := time.NewTicker(interval)
	defer timer.Stop()

	for {
		select {
		case t := <-timer.C:
			c.mu.Lock()

			for k, v := range c.data {
				diff := t.Sub(v.createdAt)
				if diff.Seconds() > interval.Seconds() {
					delete(c.data, k)
				}
			}

			c.mu.Unlock()
		}
	}
}
