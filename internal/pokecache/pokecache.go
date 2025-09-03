package pokecache

//import
import (
	"sync"
	"time"
)

//structs

type Cache struct {
	cache map[string]cacheEntry
	mutex sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

//methods

func (c *Cache) Add(key string, val []byte) {
	//make a cacheEntry
	entry := cacheEntry{
		createdAt: time.Now().UTC(),
		val:       val,
	}
	//add cacheentry to cache struct
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.cache[key] = entry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	//check if the key exists, return false if it doesnt
	c.mutex.Lock()
	defer c.mutex.Unlock()
	val, ok := c.cache[key]
	if !ok {
		return nil, false
	}
	//return the []byte and true if it does
	return val.val, true
}

func (c *Cache) reapLoop(dur time.Duration) {
	// it should remove any entries that are older than the interval

	ticker := time.NewTicker(dur)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := time.Now().UTC().Add(-dur)
		c.mutex.Lock()
		//delete entries createdat before cutoff
		for k, v := range c.cache {
			if v.createdAt.Before(cutoff) {
				delete(c.cache, k)
			}
		}
		c.mutex.Unlock()
	}
}

//funcs

func NewCache(dur time.Duration) *Cache {
	c := &Cache{
		cache: make(map[string]cacheEntry),
		// mutex is zero-initialized; value field is fine
	}
	go c.reapLoop(dur)
	return c
}
