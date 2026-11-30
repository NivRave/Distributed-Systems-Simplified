package main

import (
	"fmt"
	"sync"
)

// LoadBalancer routes requests across the servers that are currently healthy.
type LoadBalancer struct {
	activeServers []*Server // Only the servers the health checker considers alive
	currentIndex  int       // Round-robin counter
	mu            sync.Mutex

	// Quiet turns off the per-request log line. Set it before sending traffic.
	// The detection-gap scenario uses it because it routes hundreds of requests.
	Quiet bool
}

func NewLoadBalancer(initialServers []*Server) *LoadBalancer {
	return &LoadBalancer{
		activeServers: initialServers,
		currentIndex:  0,
	}
}

// UpdateActivePool is called by the health checker when a server dies or recovers.
func (lb *LoadBalancer) UpdateActivePool(healthyList []*Server) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	// The round-robin counter is left alone: the modulo in RouteRequest keeps
	// the index in bounds, and resetting it here would send extra traffic to
	// the first server after every pool change.
	lb.activeServers = healthyList
}

// RouteRequest forwards a request to the next server in round-robin order.
func (lb *LoadBalancer) RouteRequest(req string) (string, error) {
	lb.mu.Lock()
	poolSize := len(lb.activeServers)

	if poolSize == 0 {
		lb.mu.Unlock()
		return "", fmt.Errorf("[503 Service Unavailable] Zero healthy backend servers to field the request")
	}

	// Round robin: 0 % 3 = server 0, 1 % 3 = server 1, 3 % 3 = server 0 again
	selectedIndex := lb.currentIndex % poolSize
	targetServer := lb.activeServers[selectedIndex]

	lb.currentIndex++
	lb.mu.Unlock()

	// The lock is released before the call to the server, so a slow server
	// does not block routing for everyone else.
	if !lb.Quiet {
		fmt.Printf("   [LB Router]   -> Forwarding '%s' to %s\n", req, targetServer.ID)
	}

	return targetServer.ServeRequest(req)
}
