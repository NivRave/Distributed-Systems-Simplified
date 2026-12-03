package main

import (
	"sync"
	"testing"
	"time"
)

// The numbers in the README, out.txt and the slides come from these three.

func TestOneServerHoldsTheLimit(t *testing.T) {
	res := run(newCluster(1, false))

	if res.Sent != 1000 || res.Allowed != 109 {
		t.Fatalf("sent=%d allowed=%d, want sent=1000 allowed=109", res.Sent, res.Allowed)
	}
	// A bucket can never give out more than it held plus what it earned.
	most := bucketSize + ratePerSec*int(trafficFor/time.Second)
	if res.Allowed > most {
		t.Errorf("allowed %d requests, more than size plus refill (%d)", res.Allowed, most)
	}
}

func TestBucketPerServerMultipliesTheLimit(t *testing.T) {
	one := run(newCluster(1, false))
	each := run(newCluster(3, false))

	if each.Allowed != 327 {
		t.Errorf("allowed=%d with a bucket per server, want 327", each.Allowed)
	}
	if each.Allowed != 3*one.Allowed {
		t.Errorf("three buckets allowed %d, want three times one bucket (%d)", each.Allowed, 3*one.Allowed)
	}
	for _, s := range each.Servers {
		if s.Allowed != one.Allowed {
			t.Errorf("%s allowed %d, want %d: each server enforces the full limit", s.ID, s.Allowed, one.Allowed)
		}
	}
}

func TestSharedBucketHoldsTheLimit(t *testing.T) {
	one := run(newCluster(1, false))
	shared := run(newCluster(3, true))

	if shared.Allowed != one.Allowed {
		t.Errorf("shared bucket allowed %d, want the same as one server (%d)", shared.Allowed, one.Allowed)
	}
	sum := 0
	for _, s := range shared.Servers {
		sum += s.Allowed
	}
	if sum != shared.Allowed {
		t.Errorf("servers allowed %d in total, the client counted %d", sum, shared.Allowed)
	}
}

// Behaviour the slides leave out. The README describes it.

func TestBurstThenRefill(t *testing.T) {
	l := NewLimiter(bucketSize, ratePerSec)

	allowed := 0
	for i := 0; i < 15; i++ {
		if l.Allow("c", 0) {
			allowed++
		}
	}
	if allowed != 10 {
		t.Fatalf("burst of 15 at t=0: %d allowed, want 10", allowed)
	}
	if got := l.RetryAfter("c"); got != 100*time.Millisecond {
		t.Errorf("RetryAfter with an empty bucket = %v, want 100ms", got)
	}

	allowed = 0
	for i := 0; i < 6; i++ {
		if l.Allow("c", 500*time.Millisecond) {
			allowed++
		}
	}
	if allowed != 5 {
		t.Errorf("half a second later: %d of 6 allowed, want 5", allowed)
	}
}

func TestBucketNeverHoldsMoreThanItsSize(t *testing.T) {
	l := NewLimiter(bucketSize, ratePerSec)
	l.Allow("c", 0)

	// An hour of silence must not turn into an hour's worth of tokens.
	allowed := 0
	for i := 0; i < 50; i++ {
		if l.Allow("c", time.Hour) {
			allowed++
		}
	}
	if allowed != bucketSize {
		t.Errorf("after an hour idle: %d allowed at once, want %d", allowed, bucketSize)
	}
}

func TestClientsAreIsolated(t *testing.T) {
	l := NewLimiter(bucketSize, ratePerSec)

	for now := time.Duration(0); now < trafficFor; now += time.Millisecond {
		if now%requestEvery == 0 {
			l.Allow("noisy", now) // 100 requests per second
		}
		if now%(200*time.Millisecond) == 0 && !l.Allow("polite", now) { // 5 per second
			t.Fatalf("polite client rejected at t=%v while another client was flooding", now)
		}
	}
}

// Run with -race. Many requests arrive at the same instant.
func TestConcurrentAllow(t *testing.T) {
	l := NewLimiter(bucketSize, ratePerSec)

	const goroutines, perGoroutine = 50, 20
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perGoroutine; i++ {
				if l.Allow("c", 0) {
					mu.Lock()
					allowed++
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()

	if allowed != bucketSize {
		t.Errorf("%d requests allowed at t=0, want exactly the bucket size (%d)", allowed, bucketSize)
	}
}
