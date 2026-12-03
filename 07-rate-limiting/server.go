package main

import "time"

const (
	statusOK              = 200
	statusTooManyRequests = 429
)

// Server is one backend instance. It asks its limiter before doing any work.
type Server struct {
	ID      string
	limiter *Limiter
	Seen    int // requests that reached this server
	Allowed int // requests it let through
}

// NewServer returns a server that enforces the given limiter.
func NewServer(id string, limiter *Limiter) *Server {
	return &Server{ID: id, limiter: limiter}
}

// Handle answers one request: 200 if the client has a token, 429 if not.
func (s *Server) Handle(client string, now time.Duration) int {
	s.Seen++
	if !s.limiter.Allow(client, now) {
		return statusTooManyRequests
	}
	s.Allowed++
	return statusOK
}
