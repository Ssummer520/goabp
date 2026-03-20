package caching

import (
	"time"
)

type Cache interface {
	Get(key string) (any, bool)
	Set(key string, value any, expiration time.Duration)
	Delete(key string) bool
	DeleteAll()
	Exists(key string) bool
	Keys() []string
	ItemCount() int
}

type cacheItem struct {
	Value      any
	Expiration time.Time
}

func (item *cacheItem) IsExpired() bool {
	if item.Expiration.IsZero() {
		return false
	}
	return time.Now().After(item.Expiration)
}

type MemoryCache struct {
	items map[string]*cacheItem
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		items: make(map[string]*cacheItem),
	}
}

func (c *MemoryCache) Get(key string) (any, bool) {
	item, ok := c.items[key]
	if !ok || item.IsExpired() {
		delete(c.items, key)
		return nil, false
	}
	return item.Value, true
}

func (c *MemoryCache) Set(key string, value any, expiration time.Duration) {
	var exp time.Time
	if expiration > 0 {
		exp = time.Now().Add(expiration)
	}
	c.items[key] = &cacheItem{Value: value, Expiration: exp}
}

func (c *MemoryCache) Delete(key string) bool {
	if _, ok := c.items[key]; ok {
		delete(c.items, key)
		return true
	}
	return false
}

func (c *MemoryCache) DeleteAll() {
	c.items = make(map[string]*cacheItem)
}

func (c *MemoryCache) Exists(key string) bool {
	_, ok := c.Get(key)
	return ok
}

func (c *MemoryCache) Keys() []string {
	keys := make([]string, 0, len(c.items))
	for k, item := range c.items {
		if !item.IsExpired() {
			keys = append(keys, k)
		}
	}
	return keys
}

func (c *MemoryCache) ItemCount() int {
	count := 0
	for _, item := range c.items {
		if !item.IsExpired() {
			count++
		}
	}
	return count
}

func (c *MemoryCache) Cleanup() {
	for key, item := range c.items {
		if item.IsExpired() {
			delete(c.items, key)
		}
	}
}
