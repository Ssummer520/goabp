package caching

import (
	"fmt"
	"time"
)

type CacheManager struct {
	caches     map[string]Cache
	defaultTTL time.Duration
}

func NewCacheManager(defaultTTL time.Duration) *CacheManager {
	return &CacheManager{
		caches:     make(map[string]Cache),
		defaultTTL: defaultTTL,
	}
}

func (m *CacheManager) GetOrCreate(name string) Cache {
	if cache, ok := m.caches[name]; ok {
		return cache
	}
	cache := NewMemoryCache()
	m.caches[name] = cache
	return cache
}

func (m *CacheManager) Get(name string) (Cache, bool) {
	cache, ok := m.caches[name]
	return cache, ok
}

func (m *CacheManager) GetOrDefault(name string) Cache {
	cache, ok := m.Get(name)
	if !ok {
		return NewMemoryCache()
	}
	return cache
}

func (m *CacheManager) GetOrCreateWithTTL(name string, ttl time.Duration) Cache {
	if cache, ok := m.caches[name]; ok {
		return cache
	}
	cache := NewMemoryCache()
	m.caches[name] = cache
	_ = ttl
	return cache
}

func (m *CacheManager) GetDefaultTTL() time.Duration {
	return m.defaultTTL
}

func (m *CacheManager) SetDefaultTTL(d time.Duration) {
	m.defaultTTL = d
}

func (m *CacheManager) Remove(name string) {
	delete(m.caches, name)
}

func (m *CacheManager) Clear() {
	for name := range m.caches {
		delete(m.caches, name)
	}
}

func (m *CacheManager) AllCaches() map[string]Cache {
	result := make(map[string]Cache)
	for k, v := range m.caches {
		result[k] = v
	}
	return result
}

func (m *CacheManager) MakeKey(prefix, key string) string {
	return fmt.Sprintf("%s:%s", prefix, key)
}

func (m *CacheManager) MakeKeyWithParts(parts ...string) string {
	result := ""
	for i, part := range parts {
		if i > 0 {
			result += ":"
		}
		result += part
	}
	return result
}
