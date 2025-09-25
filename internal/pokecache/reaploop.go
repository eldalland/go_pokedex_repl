package pokecache

import (
	"time"
)

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mux.Lock()
		for key, entry := range c.cache {
			t := time.Now()
			if t.Sub(entry.createdAt) > interval {
				delete(c.cache, key)
			}
		}
		c.mux.Unlock()
	}
}
