package main

import (
	"sync"
	"time"
)

// Limiter keeps one bucket per client.
type Limiter struct {
	mu         sync.Mutex
	size       int
	ratePerSec int
	buckets    map[string]*Bucket
}

// NewLimiter returns a limiter that gives every client a bucket of size
// tokens, refilled at ratePerSec tokens per second.
func NewLimiter(size, ratePerSec int) *Limiter {
	return &Limiter{size: size, ratePerSec: ratePerSec, buckets: make(map[string]*Bucket)}
}

// Allow finds the client's bucket, creating a full one on first sight.
func (l *Limiter) Allow(client string, now time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[client]
	if !ok {
		b = NewBucket(l.size, l.ratePerSec, now)
		l.buckets[client] = b
	}
	return b.Allow(now)
}

// RetryAfter is how long the client has to wait before its next request
// can pass. It is what a real server puts in the Retry-After header.
func (l *Limiter) RetryAfter(client string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[client]
	if !ok {
		return 0
	}
	return b.RetryAfter()
}
