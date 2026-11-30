package main

import (
	"strings"
	"sync"
	"testing"
	"time"
)

// newTestCluster returns three healthy servers behind a quiet load balancer.
func newTestCluster() ([]*Server, *LoadBalancer, *HealthChecker) {
	servers := []*Server{
		NewServer("Server-A", "10.0.0.1"),
		NewServer("Server-B", "10.0.0.2"),
		NewServer("Server-C", "10.0.0.3"),
	}
	lb := NewLoadBalancer(servers)
	lb.Quiet = true
	return servers, lb, NewHealthChecker(servers, lb)
}

// servedBy routes one request and returns the ID of the server that answered.
func servedBy(t *testing.T, lb *LoadBalancer) string {
	t.Helper()
	resp, err := lb.RouteRequest("req")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, id := range []string{"Server-A", "Server-B", "Server-C"} {
		if strings.Contains(resp, id) {
			return id
		}
	}
	t.Fatalf("response names no known server: %q", resp)
	return ""
}

func TestRoundRobinSpreadsEvenly(t *testing.T) {
	_, lb, _ := newTestCluster()

	hits := map[string]int{}
	for i := 0; i < 300; i++ {
		hits[servedBy(t, lb)]++
	}
	for _, id := range []string{"Server-A", "Server-B", "Server-C"} {
		if hits[id] != 100 {
			t.Errorf("%s served %d of 300 requests, want 100", id, hits[id])
		}
	}
}

// Regression test for the old `currentIndex = 0` in UpdateActivePool:
// a pool update must not send the next request back to the first server.
func TestPoolUpdateKeepsRoundRobinPosition(t *testing.T) {
	servers, lb, _ := newTestCluster()

	if got := servedBy(t, lb); got != "Server-A" {
		t.Fatalf("first request went to %s, want Server-A", got)
	}
	lb.UpdateActivePool(servers) // same pool, published again
	if got := servedBy(t, lb); got != "Server-B" {
		t.Errorf("request after a pool update went to %s, want Server-B", got)
	}
}

// With a pool update before every request, the old reset sent all traffic to
// the first server. The spread has to stay even.
func TestFrequentPoolUpdatesDoNotSkewTraffic(t *testing.T) {
	servers, lb, _ := newTestCluster()

	hits := map[string]int{}
	for i := 0; i < 300; i++ {
		lb.UpdateActivePool(servers)
		hits[servedBy(t, lb)]++
	}
	for _, id := range []string{"Server-A", "Server-B", "Server-C"} {
		if hits[id] != 100 {
			t.Errorf("%s served %d of 300 requests, want 100", id, hits[id])
		}
	}
}

func TestFailoverAndRecovery(t *testing.T) {
	servers, lb, hc := newTestCluster()

	servers[1].Crash()
	hc.RunCheck()
	for i := 0; i < 20; i++ {
		if got := servedBy(t, lb); got == "Server-B" {
			t.Fatalf("request %d was routed to the crashed Server-B", i+1)
		}
	}

	servers[1].Recover()
	hc.RunCheck()
	hits := map[string]int{}
	for i := 0; i < 30; i++ {
		hits[servedBy(t, lb)]++
	}
	if hits["Server-B"] != 10 {
		t.Errorf("recovered Server-B served %d of 30 requests, want 10", hits["Server-B"])
	}
}

func TestNoHealthyServersReturnsError(t *testing.T) {
	servers, lb, hc := newTestCluster()
	for _, s := range servers {
		s.Crash()
	}
	hc.RunCheck()

	if _, err := lb.RouteRequest("req"); err == nil {
		t.Fatal("expected an error when every server is down, got nil")
	}
}

// The numbers in the README, out.txt and the slides come from the first case.
func TestDetectionGap(t *testing.T) {
	cases := []struct {
		name       string
		probeEvery time.Duration
		wantSent   int
		wantFailed int
	}{
		{"probe every 5s", 5 * time.Second, 500, 167},
		{"probe every 1s", 1 * time.Second, 100, 34},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := DefaultGapConfig()
			cfg.ProbeEvery = tc.probeEvery
			res := RunDetectionGap(cfg)

			if res.Sent != tc.wantSent || res.Failed != tc.wantFailed {
				t.Errorf("sent=%d failed=%d, want sent=%d failed=%d",
					res.Sent, res.Failed, tc.wantSent, tc.wantFailed)
			}
			if want := tc.probeEvery - cfg.CrashAt; res.Gap != want {
				t.Errorf("gap=%v, want %v", res.Gap, want)
			}
			if res.TailFailed != 0 {
				t.Errorf("%d requests failed after the probe evicted the server, want 0", res.TailFailed)
			}
		})
	}
}

// Run with -race. Requests and pool updates happen at the same time.
func TestConcurrentRoutingAndPoolUpdates(t *testing.T) {
	servers, lb, _ := newTestCluster()

	const clients, perClient = 50, 20
	var wg sync.WaitGroup
	errs := make(chan error, clients*perClient)

	stop := make(chan struct{})
	updaterDone := make(chan struct{})
	go func() {
		defer close(updaterDone)
		for {
			select {
			case <-stop:
				return
			default:
				lb.UpdateActivePool(servers)
			}
		}
	}()

	for c := 0; c < clients; c++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perClient; i++ {
				if _, err := lb.RouteRequest("req"); err != nil {
					errs <- err
				}
			}
		}()
	}
	wg.Wait()
	close(stop)
	<-updaterDone
	close(errs)

	for err := range errs {
		t.Errorf("request failed with all servers healthy: %v", err)
	}
	if lb.currentIndex != clients*perClient {
		t.Errorf("round-robin counter is %d after %d requests", lb.currentIndex, clients*perClient)
	}
}
