package main

import (
	"fmt"
	"time"
)

// GapConfig describes one detection-gap run.
// All times are on a simulated clock that advances 1ms per loop step,
// so the result is the same on every machine and every run.
type GapConfig struct {
	RequestEvery time.Duration // time between two client requests
	ProbeEvery   time.Duration // health probe interval
	CrashAt      time.Duration // when Server-B crashes (the first probe is at t=0)
	TailRequests int           // requests to send after the crash is detected
}

// DefaultGapConfig is the run shown in the README and in out.txt:
// 100 requests per second, a probe every 5 seconds, and a crash 1ms after
// a probe passed. That is the worst case for a single probe interval.
func DefaultGapConfig() GapConfig {
	return GapConfig{
		RequestEvery: 10 * time.Millisecond,
		ProbeEvery:   5 * time.Second,
		CrashAt:      1 * time.Millisecond,
		TailRequests: 100,
	}
}

// GapResult is what the clients saw.
type GapResult struct {
	Config     GapConfig
	Gap        time.Duration // crash -> the probe that noticed it
	Sent       int           // requests routed during the gap
	Failed     int           // of those, how many hit the dead server
	TailFailed int           // failures after the probe evicted the server
}

// RunDetectionGap crashes one server right after a health probe and counts
// the requests the load balancer still sends to it until the next probe.
func RunDetectionGap(cfg GapConfig) GapResult {
	sim := NewSimulation()
	sim.LB.Quiet = true
	res := GapResult{Config: cfg}
	crashed := false

	fmt.Printf("\n[Setup] %d servers | 1 request every %v | health probe every %v | simulated clock\n",
		len(sim.Servers), cfg.RequestEvery, cfg.ProbeEvery)

	// Within one millisecond the order is: request, crash, probe.
	for t := time.Duration(0); ; t += time.Millisecond {
		if t%cfg.RequestEvery == 0 {
			_, err := sim.LB.RouteRequest("gap_req")
			if crashed {
				res.Sent++
				if err != nil {
					res.Failed++
				}
			}
		}
		if t == cfg.CrashAt {
			fmt.Printf("\n[t=%s] Crash, 1ms after a passing probe. The LB does not know yet.", clock(t))
			sim.Servers[1].Crash()
			crashed = true
		}
		if t%cfg.ProbeEvery == 0 {
			fmt.Printf("\n[t=%s] Health probe\n", clock(t))
			sim.HealthChecker.RunCheck()
			if crashed {
				res.Gap = t - cfg.CrashAt
				break
			}
		}
	}

	// Traffic after the eviction: nothing should fail any more.
	for i := 0; i < cfg.TailRequests; i++ {
		if _, err := sim.LB.RouteRequest("tail_req"); err != nil {
			res.TailFailed++
		}
	}
	return res
}

// Print writes the summary that goes into out.txt.
func (r GapResult) Print() {
	fmt.Printf("\n[Result] Between the crash and the probe that noticed it (%s):\n", clock(r.Gap))
	fmt.Printf("   Requests routed:               %d\n", r.Sent)
	fmt.Printf("   200 OK:                        %d\n", r.Sent-r.Failed)
	fmt.Printf("   Failed (sent to dead server):  %d\n", r.Failed)
	fmt.Printf("   Client error rate:             %.1f%%\n", 100*float64(r.Failed)/float64(r.Sent))
	fmt.Printf("\n[After the probe] Next %d requests: %d failed.\n", r.Config.TailRequests, r.TailFailed)
}

// clock formats a simulated timestamp as seconds with millisecond precision.
func clock(t time.Duration) string {
	return fmt.Sprintf("%.3fs", t.Seconds())
}
