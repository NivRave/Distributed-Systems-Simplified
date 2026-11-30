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

// gapRun is the state of one detection-gap run.
type gapRun struct {
	cfg     GapConfig
	sim     *Simulation
	res     GapResult
	crashed bool
}

// RunDetectionGap crashes one server right after a health probe and counts
// the requests the load balancer still sends to it until the next probe.
func RunDetectionGap(cfg GapConfig) GapResult {
	g := &gapRun{cfg: cfg, sim: NewSimulation(), res: GapResult{Config: cfg}}
	g.sim.LB.Quiet = true

	fmt.Printf("\n[Setup] %d servers | 1 request every %v | health probe every %v | simulated clock\n",
		len(g.sim.Servers), cfg.RequestEvery, cfg.ProbeEvery)

	t := time.Duration(0)
	for !g.step(t) {
		t += time.Millisecond
	}
	g.res.Gap = t - cfg.CrashAt

	// Traffic after the eviction: nothing should fail any more.
	for i := 0; i < cfg.TailRequests; i++ {
		if _, err := g.sim.LB.RouteRequest("tail_req"); err != nil {
			g.res.TailFailed++
		}
	}
	return g.res
}

// step advances the simulated clock by 1ms. Order: request, crash, probe.
// It returns true once a probe has run after the crash.
func (g *gapRun) step(t time.Duration) bool {
	if t%g.cfg.RequestEvery == 0 {
		g.sendRequest()
	}
	if t == g.cfg.CrashAt {
		fmt.Printf("\n[t=%s] Crash, 1ms after a passing probe. The LB does not know yet.", clock(t))
		g.sim.Servers[1].Crash()
		g.crashed = true
	}
	if t%g.cfg.ProbeEvery == 0 {
		fmt.Printf("\n[t=%s] Health probe\n", clock(t))
		g.sim.HealthChecker.RunCheck()
		return g.crashed
	}
	return false
}

// sendRequest routes one request and, after the crash, counts how it went.
func (g *gapRun) sendRequest() {
	_, err := g.sim.LB.RouteRequest("gap_req")
	if !g.crashed {
		return
	}
	g.res.Sent++
	if err != nil {
		g.res.Failed++
	}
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
