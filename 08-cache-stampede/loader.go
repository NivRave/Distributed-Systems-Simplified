package main

import "time"

// Loader is what the server asks when the cache misses. Without onePerKey
// every miss starts its own database query. With it, a key has at most one
// query running, and later misses wait for that one.
type Loader struct {
	db        *Database
	onePerKey bool
	running   map[string]*Query
	Waited    int // misses that joined a query instead of starting one
}

// NewLoader returns a loader in front of db.
func NewLoader(db *Database, onePerKey bool) *Loader {
	return &Loader{db: db, onePerKey: onePerKey, running: make(map[string]*Query)}
}

// Load gets key from the database for req. With onePerKey set, a request
// that arrives while a query for the same key is running does not start
// another one. It waits for the query that is already on its way.
func (l *Loader) Load(key string, req *Request, now time.Duration) {
	if l.onePerKey {
		if q, running := l.running[key]; running {
			q.For = append(q.For, req)
			l.Waited++
			return
		}
	}
	q := l.db.Start(key, now, req)
	if l.onePerKey {
		l.running[key] = q
	}
}

// Done forgets q once it has returned, so the next miss starts a new query.
func (l *Loader) Done(q *Query) {
	if l.running[q.Key] == q {
		delete(l.running, q.Key)
	}
}
