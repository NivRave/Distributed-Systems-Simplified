package main

import (
	"bytes"
	"testing"
	"time"
)

// The numbers in the README, out.txt and the slides come from these three.

func TestQuietKeyCostsOneQuery(t *testing.T) {
	s := run(quietEvery, false)
	db := s.loader.db

	if s.Requests != 20 || s.FromCache != 19 || s.Missed != 1 {
		t.Fatalf("requests=%d from cache=%d missed=%d, want 20, 19, 1", s.Requests, s.FromCache, s.Missed)
	}
	if db.Queries != 1 || db.MostAtOnce != 1 {
		t.Errorf("queries=%d most at once=%d, want 1 and 1", db.Queries, db.MostAtOnce)
	}
	if got := lastAnswer(s); got != dbRead {
		t.Errorf("miss answered %v after the expiry, want %v", got, dbRead)
	}
}

func TestHotKeyStampedes(t *testing.T) {
	s := run(hotEvery, false)
	db := s.loader.db

	if s.Requests != 2000 || s.FromCache != 1950 || s.Missed != 50 {
		t.Fatalf("requests=%d from cache=%d missed=%d, want 2000, 1950, 50", s.Requests, s.FromCache, s.Missed)
	}
	if db.Queries != 50 || db.MostAtOnce != 50 || db.Repeats != 49 {
		t.Errorf("queries=%d most at once=%d repeats=%d, want 50, 50, 49", db.Queries, db.MostAtOnce, db.Repeats)
	}
	if got := lastAnswer(s); got != 99*time.Millisecond {
		t.Errorf("last miss answered %v after the expiry, want 99ms", got)
	}
}

func TestOneLoaderMakesOneQuery(t *testing.T) {
	s := run(hotEvery, true)
	db := s.loader.db

	if s.Missed != 50 {
		t.Fatalf("missed=%d, want 50: the fix does not change what misses", s.Missed)
	}
	if db.Queries != 1 || db.MostAtOnce != 1 || db.Repeats != 0 {
		t.Errorf("queries=%d most at once=%d repeats=%d, want 1, 1, 0", db.Queries, db.MostAtOnce, db.Repeats)
	}
	if s.loader.Waited != 49 {
		t.Errorf("waited=%d, want 49", s.loader.Waited)
	}
}

// Behaviour the slides leave out or state without numbers. The README
// describes it.

func TestWaitersAreAnsweredTogether(t *testing.T) {
	s := run(hotEvery, true)

	for _, req := range s.missed {
		if req.Answered != ttl+dbRead {
			t.Errorf("miss at %v answered at %v, want %v: the moment the one query returns", req.Arrived, req.Answered, ttl+dbRead)
		}
		if wait := req.Answered - req.Arrived; wait > dbRead {
			t.Errorf("miss at %v waited %v, longer than one database read", req.Arrived, wait)
		}
	}
}

func TestPileFollowsTrafficAndReadTime(t *testing.T) {
	for _, tc := range []struct {
		every time.Duration
		want  int
	}{
		{hotEvery, 50},
		{2 * time.Millisecond, 25},
		{10 * time.Millisecond, 5},
	} {
		got := run(tc.every, false).loader.db.Queries
		if got != tc.want || got != int(dbRead/tc.every) {
			t.Errorf("one request every %v: %d queries, want %d (read time / time between requests)", tc.every, got, tc.want)
		}
	}
}

func TestNoQueryWhileFresh(t *testing.T) {
	s := simulate([]string{hotKey}, hotEvery, ttl, false)

	if q := s.loader.db.Queries; q != 0 || s.FromCache != s.Requests {
		t.Errorf("before the expiry: %d queries, %d of %d from cache; want 0 queries, all from cache", q, s.FromCache, s.Requests)
	}
}

func TestOneLoaderPerKeyNotPerCache(t *testing.T) {
	s := simulate([]string{"trending_news:1", "trending_news:2"}, hotEvery, runFor, true)
	db := s.loader.db

	// Both keys expire in the same step. Each gets its own query, and the
	// two run side by side: neither waits for the other to finish.
	if db.Queries != 2 || db.MostAtOnce != 2 {
		t.Errorf("queries=%d most at once=%d, want 2 and 2: one per key", db.Queries, db.MostAtOnce)
	}
	if s.loader.Waited != 98 {
		t.Errorf("waited=%d, want 98: 49 per key", s.loader.Waited)
	}
	if got := lastAnswer(s); got != dbRead {
		t.Errorf("last miss answered %v after the expiry, want %v", got, dbRead)
	}
}

func TestOutputIsStable(t *testing.T) {
	var a, b bytes.Buffer
	RunAll(&a)
	RunAll(&b)
	if a.String() != b.String() {
		t.Error("two runs printed different output")
	}
}
