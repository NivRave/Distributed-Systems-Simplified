package main

import "time"

// Query is one database read. For holds every request that is waiting on it.
type Query struct {
	Key   string
	Value string
	Ends  time.Duration // simulated time at which the answer is back
	For   []*Request
}

// Database answers every read after the same fixed time, as in Part 05.
// It counts what it was asked to do.
type Database struct {
	readTime   time.Duration
	running    []*Query
	Queries    int // queries started
	MostAtOnce int // the most queries running at the same time
	Repeats    int // queries started while one for the same key was running
}

// NewDatabase returns a database that takes readTime to answer a read.
func NewDatabase(readTime time.Duration) *Database {
	return &Database{readTime: readTime}
}

// Start begins a read of key for req. The answer is back readTime from now.
func (d *Database) Start(key string, now time.Duration, req *Request) *Query {
	for _, q := range d.running {
		if q.Key == key {
			d.Repeats++
			break
		}
	}
	q := &Query{Key: key, Value: "value of " + key, Ends: now + d.readTime, For: []*Request{req}}
	d.running = append(d.running, q)
	d.Queries++
	d.MostAtOnce = max(d.MostAtOnce, len(d.running))
	return q
}

// Finished removes and returns the queries whose answer is back at now,
// in the order they were started.
func (d *Database) Finished(now time.Duration) []*Query {
	var done, still []*Query
	for _, q := range d.running {
		if q.Ends <= now {
			done = append(done, q)
		} else {
			still = append(still, q)
		}
	}
	d.running = still
	return done
}
