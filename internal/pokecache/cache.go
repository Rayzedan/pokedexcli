package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	interval time.Duration
	entry    map[string]cacheEntry
	m        sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	c := Cache{interval: interval, entry: make(map[string]cacheEntry)}
	c.reapLoop()
	return &c
}

func (c *Cache) Add(key string, val []byte) {
	c.m.Lock()
	defer c.m.Unlock()
	_, ok := c.entry[key]
	if !ok {
		c.entry[key] = cacheEntry{time.Now(), val}
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.m.Lock()
	defer c.m.Unlock()
	val, ok := c.entry[key]
	if !ok {
		return nil, false
	}
	return val.val, true
}

func (c* Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
    go func() {
		for t := range ticker.C {
			c.m.Lock()
			for k, v := range c.entry {
				if t.After(v.createdAt.Add(c.interval)) {
					delete(c.entry, k)
				}
			}
			c.m.Unlock()
        }
    }()
}
