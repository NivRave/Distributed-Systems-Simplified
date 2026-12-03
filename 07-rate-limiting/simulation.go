package main

import (
	"fmt"
	"time"
)

// The limit every scenario enforces, and the traffic every scenario sends.
const (
	bucketSize   = 10                    // tokens a bucket holds
	ratePerSec   = 10                    // tokens added per second: the limit
	requestEvery = 10 * time.Millisecond // client-A sends 100 requests per second
	trafficFor   = 10 * time.Second
	client       = "client-A"
)

// Result is what one scenario counted.
type Result struct {
	Sent    int
	Allowed int
	Servers []*Server
}

// newCluster builds n servers. This is the only difference between the
// scenarios: either every server gets its own limiter, or all of them
// share one.
func newCluster(n int, shared bool) []*Server {
	one := NewLimiter(bucketSize, ratePerSec)
	servers := make([]*Server, n)
	for i := range servers {
		limiter := one
		if !shared {
			limiter = NewLimiter(bucketSize, ratePerSec)
		}
		servers[i] = NewServer(fmt.Sprintf("Server-%c", 'A'+i), limiter)
	}
	return servers
}

// run sends client-A's traffic through a round-robin balancer on a
// simulated clock that advances 1ms per step.
func run(servers []*Server) Result {
	lb := NewBalancer(servers)
	res := Result{Servers: servers}
	for t := time.Duration(0); t < trafficFor; t += time.Millisecond {
		if t%requestEvery != 0 {
			continue
		}
		res.Sent++
		if lb.Pick().Handle(client, t) == statusOK {
			res.Allowed++
		}
	}
	return res
}

// printPerServer writes one line per server: what it saw and what it allowed.
func (r Result) printPerServer() {
	for _, s := range r.Servers {
		fmt.Printf("   %s: %4d seen | %3d allowed\n", s.ID, s.Seen, s.Allowed)
	}
}

func heading(title, goal string) {
	fmt.Println("\n-----------------------------------------------------")
	fmt.Println(title)
	fmt.Println("Goal: " + goal)
	fmt.Println("-----------------------------------------------------")
}

// RunAll runs the three scenarios and prints what goes into out.txt.
func RunAll() {
	fmt.Println("=== Rate Limiting: Token Bucket Simulation ===")
	perSecond := int(time.Second / requestEvery)
	seconds := int(trafficFor / time.Second)

	heading("Scenario 1: One Server", "See what the limit allows with a single bucket.")
	fmt.Println("\n[Setup] 1 server, 1 bucket")
	fmt.Printf("[Setup] limit %d req/s | %s: %d req/s for %ds\n", ratePerSec, client, perSecond, seconds)
	one := run(newCluster(1, false))
	fmt.Println("\n[Result]")
	fmt.Printf("   %s: %d sent | %d allowed | %d rejected (429)\n",
		client, one.Sent, one.Allowed, one.Sent-one.Allowed)
	fmt.Printf("   Of those: %d from the full bucket, %d from the refill.\n", bucketSize, one.Allowed-bucketSize)

	heading("Scenario 2: Three Servers, a Bucket Each", "Give every server its own limiter.")
	fmt.Println("\n[Setup] 3 servers, a bucket on each")
	fmt.Println("[Setup] same limit, same traffic, round robin")
	each := run(newCluster(3, false))
	fmt.Println("\n[Result]")
	each.printPerServer()
	fmt.Printf("   %s: %d sent | %d allowed\n", client, each.Sent, each.Allowed)
	fmt.Printf("   That is %.1f times what one bucket allowed.\n", float64(each.Allowed)/float64(one.Allowed))

	heading("Scenario 3: Three Servers, One Shared Bucket", "Let all three servers ask the same limiter.")
	fmt.Println("\n[Setup] 3 servers, one shared bucket")
	fmt.Println("[Setup] same limit, same traffic, round robin")
	shared := run(newCluster(3, true))
	fmt.Println("\n[Result]")
	shared.printPerServer()
	fmt.Printf("   %s: %d sent | %d allowed\n", client, shared.Sent, shared.Allowed)
}
