package main

import "time"

// tokenCost is the price of one request: one token, counted in thousandths.
// Tokens are whole numbers, so the counts in out.txt are exact.
const tokenCost = 1000

// Bucket is a token bucket. It holds up to capacity tokens and earns
// ratePerSec new ones every second.
type Bucket struct {
	capacity   int64         // the most it can hold, in thousandths of a token
	ratePerSec int64         // tokens per second, which is thousandths per millisecond
	tokens     int64         // what it holds now, in thousandths of a token
	last       time.Duration // simulated time of the last call
}

// NewBucket returns a full bucket that holds size tokens.
func NewBucket(size, ratePerSec int, now time.Duration) *Bucket {
	full := int64(size) * tokenCost
	return &Bucket{capacity: full, ratePerSec: int64(ratePerSec), tokens: full, last: now}
}

// Allow adds the tokens earned since the last call, then tries to take one.
func (b *Bucket) Allow(now time.Duration) bool {
	elapsed := now - b.last
	b.last = now
	b.tokens += int64(elapsed/time.Millisecond) * b.ratePerSec
	if b.tokens > b.capacity {
		b.tokens = b.capacity
	}
	if b.tokens < tokenCost {
		return false
	}
	b.tokens -= tokenCost
	return true
}

// RetryAfter is how long a rejected client has to wait for the next token.
func (b *Bucket) RetryAfter() time.Duration {
	if b.tokens >= tokenCost {
		return 0
	}
	missing := tokenCost - b.tokens
	ms := (missing + b.ratePerSec - 1) / b.ratePerSec // round up to a whole millisecond
	return time.Duration(ms) * time.Millisecond
}
