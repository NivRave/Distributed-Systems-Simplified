package main

import "time"

type entry struct {
	value   string
	expires time.Duration // simulated time at which the value stops being fresh
}

// Cache holds one value per key for a fixed time to live. It is a small
// copy of the cache from Part 05, without the size limit and eviction.
type Cache struct {
	ttl     time.Duration
	entries map[string]entry
}

// NewCache returns an empty cache whose values live for ttl.
func NewCache(ttl time.Duration) *Cache {
	return &Cache{ttl: ttl, entries: make(map[string]entry)}
}

// Get returns the value for key while it is fresh: before its expiry time.
func (c *Cache) Get(key string, now time.Duration) (string, bool) {
	e, ok := c.entries[key]
	if !ok || now >= e.expires {
		return "", false
	}
	return e.value, true
}

// Set stores value for key. It expires ttl from now.
func (c *Cache) Set(key, value string, now time.Duration) {
	c.entries[key] = entry{value: value, expires: now + c.ttl}
}
