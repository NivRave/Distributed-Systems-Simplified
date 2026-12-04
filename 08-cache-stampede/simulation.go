package main

import (
	"fmt"
	"io"
	"time"
)

// The settings every scenario shares.
const (
	dbRead     = 50 * time.Millisecond  // every database read takes this long
	ttl        = time.Second            // a cached value expires this long after it is stored
	runFor     = 2 * time.Second        // the key is in the cache at the start, so it expires once
	hotEvery   = time.Millisecond       // the hot key: 1000 requests a second
	quietEvery = 100 * time.Millisecond // the quiet key: 10 requests a second
	hotKey     = "trending_news:1"
)

// simulate runs a simulated clock that advances 1ms per step, from 0 up to
// until. Every requestEvery, one request arrives for each key. Every key
// is in the cache when the clock starts. Queries that finish in a step are
// handled before the requests that arrive in it.
func simulate(keys []string, requestEvery, until time.Duration, onePerKey bool) *Server {
	cache := NewCache(ttl)
	db := NewDatabase(dbRead)
	s := NewServer(cache, NewLoader(db, onePerKey))
	for _, k := range keys {
		cache.Set(k, "value of "+k, 0)
	}
	for now := time.Duration(0); now < until; now += time.Millisecond {
		for _, q := range db.Finished(now) {
			s.Finish(q, now)
		}
		if now%requestEvery == 0 {
			for _, k := range keys {
				s.Fetch(k, now)
			}
		}
	}
	return s
}

// run is one scenario: the hot key, read every requestEvery for the whole run.
func run(requestEvery time.Duration, onePerKey bool) *Server {
	return simulate([]string{hotKey}, requestEvery, runFor, onePerKey)
}

// lastAnswer is how long after the expiry the last miss got its value.
// The keys were stored at 0, so they all expired at ttl.
func lastAnswer(s *Server) time.Duration {
	var last time.Duration
	for _, req := range s.missed {
		last = max(last, req.Answered)
	}
	return last - ttl
}

func heading(w io.Writer, title, goal string) {
	fmt.Fprintln(w, "\n-----------------------------------------------------")
	fmt.Fprintln(w, title)
	fmt.Fprintln(w, "Goal: "+goal)
	fmt.Fprintln(w, "-----------------------------------------------------")
}

// printResult writes the counts every scenario shares.
func printResult(w io.Writer, s *Server) {
	db := s.loader.db
	fmt.Fprintln(w, "\n[Result]")
	fmt.Fprintf(w, "   Requests: %4d | from cache: %4d | missed: %2d\n", s.Requests, s.FromCache, s.Missed)
	fmt.Fprintf(w, "   DB queries: %2d | most at once: %2d\n", db.Queries, db.MostAtOnce)
}

// RunAll runs the three scenarios and prints what goes into out.txt.
func RunAll(w io.Writer) {
	fmt.Fprintln(w, "=== Cache Stampede Simulation ===")

	heading(w, "Scenario 1: A Quiet Key", "See what one expiry costs when traffic is light.")
	fmt.Fprintf(w, "\n[Setup] quiet key: 1 request every %v (%d a second)\n", quietEvery, time.Second/quietEvery)
	fmt.Fprintf(w, "[Setup] DB read %v | key expires %v into a %v run\n", dbRead, ttl, runFor)
	quiet := run(quietEvery, false)
	printResult(w, quiet)
	fmt.Fprintf(w, "   The miss was answered %v after the key expired.\n", lastAnswer(quiet))

	heading(w, "Scenario 2: A Hot Key", "See what the same expiry costs on a busy key.")
	fmt.Fprintf(w, "\n[Setup] hot key: 1 request every %v (%d a second)\n", hotEvery, time.Second/hotEvery)
	fmt.Fprintln(w, "[Setup] same DB, same expiry, same run")
	hot := run(hotEvery, false)
	printResult(w, hot)
	fmt.Fprintf(w, "   %d of those %d queries fetched a value already on its way.\n",
		hot.loader.db.Repeats, hot.loader.db.Queries)
	fmt.Fprintf(w, "   The last miss was answered %v after the key expired.\n", lastAnswer(hot))

	heading(w, "Scenario 3: One Loader per Key", "Let only the first miss ask the database.")
	fmt.Fprintln(w, "\n[Setup] hot key, one loader per key")
	fmt.Fprintln(w, "[Setup] same traffic, same DB, same expiry, same run")
	one := run(hotEvery, true)
	printResult(w, one)
	fmt.Fprintf(w, "   The other %d misses waited for that one query.\n", one.loader.Waited)
	fmt.Fprintf(w, "   The last miss was answered %v after the key expired.\n", lastAnswer(one))
}
