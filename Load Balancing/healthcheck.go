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

// RunCheck probes every server once.
// A real health checker runs this on a time.Ticker. The simulation calls it
// directly so the output is the same on every run.
func (hc *HealthChecker) RunCheck() {
	var healthyPool []*Server
	poolChanged := false

	for _, srv := range hc.allServers {
		// Health probe
		err := srv.Ping()
		isDead := (err != nil)

		// State Change Tracker: Just died
		if isDead && !hc.knownDead[srv.ID] {
			fmt.Printf("   \033[31m[HealthCheck]\033[0m Probe Failed! Node %s is DEAD. Evicting from LB pool.\n", srv.ID)
			hc.knownDead[srv.ID] = true
			poolChanged = true
		} else if !isDead && hc.knownDead[srv.ID] {
			// State Change Tracker: Just recovered
			fmt.Printf("   \033[32m[HealthCheck]\033[0m Probe Restored! Node %s is HEALTHY. Re-attaching to LB pool.\n", srv.ID)
			hc.knownDead[srv.ID] = false
			poolChanged = true
		}

		if !isDead {
			healthyPool = append(healthyPool, srv)
		}
	}

	// Publish the new pool so the load balancer stops routing to dead servers.
	if poolChanged {
		hc.lb.UpdateActivePool(healthyPool)
		fmt.Printf("   [HealthCheck] LB Active Pool sync updated. Target Servers available: %d/%d\n", len(healthyPool), len(hc.allServers))
	} else if len(healthyPool) == len(hc.allServers) {
		// Log just for initial setup sanity
		fmt.Printf("   [HealthCheck] Sweep Complete. All %d servers are healthy.\n", len(hc.allServers))
	}
}
