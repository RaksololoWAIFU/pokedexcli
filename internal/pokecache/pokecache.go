package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	scores map[string]cacheEntry
	mux    *sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) Cache {
	map_creator := Cache{
		scores: make(map[string]cacheEntry),
		mux:    &sync.Mutex{},
	}
	go map_creator.reapLoop(interval)

	return map_creator

}

func (c *Cache) Add(key string, val []byte) {
	c.mux.Lock()
	defer c.mux.Unlock()

	c.scores[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}

}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	defer c.mux.Unlock()
	value, ok := c.scores[key]
	if ok {
		return value.val, true
	} else {
		return nil, false
	}
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.mux.Lock()
		for key, entry := range c.scores {
			if time.Since(entry.createdAt) > interval {

				delete(c.scores, key)
			}

		}
		c.mux.Unlock()
	}
}
