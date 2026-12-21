package util

// StringCache caches string values by key.
type StringCache struct {
	cache map[string]string
}

// StringCacheGetFn computes a string cache value.
type StringCacheGetFn func() string

// NewStringCache creates an empty string cache.
func NewStringCache() *StringCache {
	return &StringCache{
		cache: map[string]string{},
	}
}

// Get returns a cached value or computes and stores it on a cache miss.
func (sc *StringCache) Get(key string, fn StringCacheGetFn) string {
	if val, ok := sc.cache[key]; ok {
		return val
	}
	val := fn()
	sc.cache[key] = val
	return val
}
