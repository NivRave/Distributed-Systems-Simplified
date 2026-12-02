package main

// Balancer sends requests to the servers in turn. It is the round robin
// from Part 06, without the health checks.
type Balancer struct {
	servers []*Server
	next    int
}

// NewBalancer returns a round-robin balancer over the servers.
func NewBalancer(servers []*Server) *Balancer {
	return &Balancer{servers: servers}
}

// Pick returns the server for the next request.
func (b *Balancer) Pick() *Server {
	s := b.servers[b.next%len(b.servers)]
	b.next++
	return s
}
