package main

import (
	"fmt"
)

// HealthChecker probes every server and tells the load balancer which ones are alive.
type HealthChecker struct {
	allServers []*Server
	lb         *LoadBalancer
	knownDead  map[string]bool // Lets us log only when a server changes state.
}

func NewHealthChecker(servers []*Server, lb *LoadBalancer) *HealthChecker {
	return &HealthChecker{
		allServers: servers,
		lb:         lb,
		knownDead:  make(map[string]bool),
	}
}

// RunCheck probes every server once and publishes the healthy ones.
// A real health checker runs this on a time.Ticker. The simulation calls it
// directly so the output is the same on every run.
func (hc *HealthChecker) RunCheck() {
	var healthy []*Server
	changed := false
	for _, srv := range hc.allServers {
		alive := srv.Ping() == nil
		if hc.recordState(srv, alive) {
			changed = true
		}
		if alive {
			healthy = append(healthy, srv)
		}
	}
	hc.publish(healthy, changed)
}

// recordState logs a server that just died or just recovered.
// It returns true when the server's state changed since the last probe.
func (hc *HealthChecker) recordState(srv *Server, alive bool) bool {
	wasDead := hc.knownDead[srv.ID]
	switch {
	case !alive && !wasDead:
		fmt.Printf("   \033[31m[HealthCheck]\033[0m Probe Failed! Node %s is DEAD. Evicting from LB pool.\n", srv.ID)
	case alive && wasDead:
		fmt.Printf("   \033[32m[HealthCheck]\033[0m Probe Restored! Node %s is HEALTHY. Re-attaching to LB pool.\n", srv.ID)
	default:
		return false
	}
	hc.knownDead[srv.ID] = !alive
	return true
}

// publish hands the new pool to the load balancer, so it stops routing to dead servers.
func (hc *HealthChecker) publish(healthy []*Server, changed bool) {
	if changed {
		hc.lb.UpdateActivePool(healthy)
		fmt.Printf("   [HealthCheck] LB Active Pool sync updated. Target Servers available: %d/%d\n", len(healthy), len(hc.allServers))
	} else if len(healthy) == len(hc.allServers) {
		fmt.Printf("   [HealthCheck] Sweep Complete. All %d servers are healthy.\n", len(hc.allServers))
	}
}
