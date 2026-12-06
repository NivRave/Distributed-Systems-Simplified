package main

import "time"

// Request is one read of a key. Answered is set when its value arrives.
type Request struct {
	Arrived  time.Duration
	Answered time.Duration
}

// Server reads through its cache and counts what happened to every request.
type Server struct {
	cache     *Cache
	loader    *Loader
	Requests  int
	FromCache int
	Missed    int
	missed    []*Request // the requests that missed, to see when they were answered
}

// NewServer returns a server with a cache in front of the loader.
func NewServer(cache *Cache, loader *Loader) *Server {
	return &Server{cache: cache, loader: loader}
}

// Fetch is the cache-aside read from Part 05: check the cache, and on a
// miss ask the database.
func (s *Server) Fetch(key string, now time.Duration) {
	req := &Request{Arrived: now}
	s.Requests++
	if _, ok := s.cache.Get(key, now); ok {
		s.FromCache++
		return
	}
	s.Missed++
	s.missed = append(s.missed, req)
	s.loader.Load(key, req, now)
}

// Finish runs when a database query returns. The value is saved, and
// every request that was waiting on the query gets its answer.
func (s *Server) Finish(q *Query, now time.Duration) {
	s.cache.Set(q.Key, q.Value, now)
	s.loader.Done(q)
	for _, req := range q.For {
		req.Answered = now
	}
}
