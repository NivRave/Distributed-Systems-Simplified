# Load Balancing & Health Checks

Part 06 of Distributed Systems Simplified.

A load balancer spreads requests across several backend servers. A health checker probes those servers and tells the load balancer which ones are alive. This project simulates both in Go, and measures what happens in the time between a server crashing and the health checker noticing.

## The concepts

1. **Round-robin routing.** Requests go to the servers in turn: A, B, C, A, B, C. Each server gets the same share.

2. **Active health checks.** The health checker calls every server (in production, an HTTP endpoint such as `/healthz`) on a fixed interval. A server that does not answer is marked dead.

3. **Failover.** A dead server is removed from the load balancer's pool, so new requests go only to the servers that are left. When the server answers probes again, it goes back into the pool.

4. **The detection gap.** A probe only runs every few seconds. If a server crashes right after a probe, the load balancer keeps sending it traffic until the next probe. Every request sent there in that window fails.

## How the code maps to the concepts

| Concept | Code |
| :--- | :--- |
| Backend server | `Server` in `server.go`. `Ping()` is the health endpoint, `ServeRequest()` handles a request. |
| Crash and recovery | `Crash()` and `Recover()` flip the `IsAlive` flag. |
| Round robin | `next` in `loadbalancer.go` picks `activeServers[currentIndex % len(activeServers)]` and increments the counter. `RouteRequest` forwards the request to that server. |
| Health checker | `HealthChecker.RunCheck()` in `healthcheck.go` probes every server and publishes the healthy ones with `UpdateActivePool`. |
| Detection gap | `RunDetectionGap` in `detection_gap.go`. Its `step` method advances a simulated clock by 1ms: request, crash, probe. |

### Files

* `server.go`: the backend server.
* `loadbalancer.go`: round-robin routing over the healthy pool.
* `healthcheck.go`: the health checker.
* `simulation.go`: scenarios 1 to 3.
* `detection_gap.go`: scenario 4.
* `loadbalancer_test.go`: tests.
* `out.txt`: the output of `go run .`, saved as is.

## How to run

```bash
cd "Load Balancing"
go run .
go test -race ./...
```

`out.txt` contains the terminal colour codes the program prints. To read it without them:

```bash
sed 's/\x1b\[[0-9;]*m//g' out.txt
```

## The scenarios

All output below is copied from `out.txt`.

### 1. Round robin

```text
[Actions] Sending 6 requests through the Load Balancer, one at a time:
   [LB Router]   -> Forwarding 'Client_Req_1' to Server-A
   <- [Client] RX: 200 OK Response from Server-A (10.0.0.1)
   [LB Router]   -> Forwarding 'Client_Req_2' to Server-B
   <- [Client] RX: 200 OK Response from Server-B (10.0.0.2)
   [LB Router]   -> Forwarding 'Client_Req_3' to Server-C
   ...
   [LB Router]   -> Forwarding 'Client_Req_4' to Server-A
```

Six requests, two per server, in the order A, B, C, A, B, C.

### 2. Failover

```text
[SIMULATION] 💥 Hardware Failure -> Server-B has CRASHED!

[Background] Health Checker sweeps the cluster...
   [HealthCheck] Probe Failed! Node Server-B is DEAD. Evicting from LB pool.
   [HealthCheck] LB Active Pool sync updated. Target Servers available: 2/3

[Actions] Firing 4 new client requests:
   [LB Router]   -> Forwarding 'Client_Req_1' to Server-A
   [LB Router]   -> Forwarding 'Client_Req_2' to Server-C
   [LB Router]   -> Forwarding 'Client_Req_3' to Server-A
   [LB Router]   -> Forwarding 'Client_Req_4' to Server-C
```

The probe runs before any request is sent, so no request reaches Server-B and none fails. Scenario 4 shows what happens when the timing is less kind.

### 3. Recovery

```text
[SIMULATION] 🛠️ Systems Admin intervened -> Server-B is BACK ONLINE!

[Background] Health Checker sweeps the cluster...
   [HealthCheck] Probe Restored! Node Server-B is HEALTHY. Re-attaching to LB pool.
   [HealthCheck] LB Active Pool sync updated. Target Servers available: 3/3

[Actions] Firing 3 final requests to confirm normal operation:
   [LB Router]   -> Forwarding 'Client_Req_1' to Server-B
   [LB Router]   -> Forwarding 'Client_Req_2' to Server-C
   [LB Router]   -> Forwarding 'Client_Req_3' to Server-A
```

Server-B is back in the pool and gets traffic again. The first request goes to B and not A because the round-robin counter keeps its position when the pool changes.

### 4. The detection gap

Setup: 3 servers, one request every 10ms (100 per second), a health probe every 5 seconds. Server-B crashes 1ms after passing a probe.

```text
[t=0.000s] Health probe
   [HealthCheck] Sweep Complete. All 3 servers are healthy.

[t=0.001s] Crash, 1ms after a passing probe. The LB does not know yet.
[SIMULATION] 💥 Hardware Failure -> Server-B has CRASHED!

[t=5.000s] Health probe
   [HealthCheck] Probe Failed! Node Server-B is DEAD. Evicting from LB pool.
   [HealthCheck] LB Active Pool sync updated. Target Servers available: 2/3

[Result] Between the crash and the probe that noticed it (4.999s):
   Requests routed:               500
   200 OK:                        333
   Failed (sent to dead server):  167
   Client error rate:             33.4%

[After the probe] Next 100 requests: 0 failed.
```

For 4.999 seconds the load balancer sent every third request to a dead server: 167 of 500 failed. After the probe, none did.

The number follows from three settings: request rate, probe interval and pool size. With a 1 second probe interval the same run loses 34 of 100 requests (see `TestDetectionGap`). A shorter interval makes the gap smaller but never removes it.

## What is simplified

* **Simulated clock.** Scenario 4 advances time 1ms per loop step instead of waiting. The result is the same on every run. It also means the numbers describe this model, not a benchmark of a real load balancer.
* **Worst-case timing.** The crash is placed 1ms after a probe. A crash at a random moment would wait half an interval on average.
* **One failed probe is enough.** Real health checkers usually wait for several failed probes in a row before removing a server, which makes the gap longer.
* **No retries and no passive checks.** Production load balancers also react to failed requests: they retry on another server or eject a server after a number of errors. This project has neither, so every request sent to the dead server is lost.
* **Requests are sent one at a time** in the scenarios. The load balancer itself is safe for concurrent use, and `TestConcurrentRoutingAndPoolUpdates` checks that with the race detector.
