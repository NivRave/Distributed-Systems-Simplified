# Rate Limiting

Part 07 of Distributed Systems Simplified.

A rate limiter gives each client a budget of requests and rejects the ones over it. This project builds one in Go, a token bucket, and then runs it on three servers to show what happens when every server keeps its own count.

## The idea

A rate limiter only counts what it sees. If three servers each count on their own, the limit is multiplied by three.

## The concepts

1. **Token bucket.** A bucket holds tokens. Every request takes one. A request that finds the bucket empty is rejected. New tokens are added at a fixed rate, so over time a client gets that many requests per second.

2. **One bucket per server.** Put the same limiter on three servers behind a load balancer. Each server sees a third of the client's requests and applies the full limit to that third. Every server is correct, and the client still gets three times the limit.

3. **One shared bucket.** If all three servers ask the same bucket, the limit holds again. In production that bucket lives in a store every server can reach, such as Redis.

## How the code maps to the concepts

| Concept | Code |
| :--- | :--- |
| Token bucket | `Bucket` in `bucket.go`. `Allow` adds the tokens earned since the last call, then tries to take one. |
| One bucket per client | `Limiter` in `limiter.go` keeps a map of buckets and creates a full one the first time it sees a client. |
| Server | `Server` in `server.go` asks its limiter and answers 200 or 429. |
| Load balancer | `Balancer` in `balancer.go`, the round robin from Part 06. |
| A bucket each, or one shared | `newCluster` in `simulation.go`. |

The only difference between "a bucket on every server" and "one shared bucket" is which limiter each server is handed:

```go
one := NewLimiter(bucketSize, ratePerSec)
for i := range servers {
	limiter := one
	if !shared {
		limiter = NewLimiter(bucketSize, ratePerSec)
	}
	servers[i] = NewServer(fmt.Sprintf("Server-%c", 'A'+i), limiter)
}
```

### Files

* `bucket.go`: the token bucket.
* `limiter.go`: one bucket per client.
* `server.go`: a backend server that enforces a limiter.
* `balancer.go`: round robin over the servers.
* `simulation.go`: the three scenarios.
* `limiter_test.go`: tests.
* `out.txt`: the output of `go run .`, saved as is.

## How to run

```bash
cd 07-rate-limiting
go run .
go test -race ./...
```

## The scenarios

The limit is 10 requests per second and a bucket holds 10 tokens. One client sends 100 requests per second for 10 seconds, 1000 requests in all. The same traffic runs three times. All output below is copied from `out.txt`.

### 1. One server

```text
[Setup] 1 server, 1 bucket
[Setup] limit 10 req/s | client-A: 100 req/s for 10s

[Result]
   client-A: 1000 sent | 109 allowed | 891 rejected (429)
   Of those: 10 from the full bucket, 99 from the refill.
```

This is what the limit allows. The bucket starts full, so the first 10 requests pass at once. After that a request passes each time a token has been earned.

### 2. Three servers, a bucket each

```text
[Setup] 3 servers, a bucket on each
[Setup] same limit, same traffic, round robin

[Result]
   Server-A:  334 seen | 109 allowed
   Server-B:  333 seen | 109 allowed
   Server-C:  333 seen | 109 allowed
   client-A: 1000 sent | 327 allowed
   That is 3.0 times what one bucket allowed.
```

Each server allowed 109, exactly as in scenario 1. No server did anything wrong. The client got 327 requests through because nobody counted the total.

### 3. Three servers, one shared bucket

```text
[Setup] 3 servers, one shared bucket
[Setup] same limit, same traffic, round robin

[Result]
   Server-A:  334 seen |  37 allowed
   Server-B:  333 seen |  36 allowed
   Server-C:  333 seen |  36 allowed
   client-A: 1000 sent | 109 allowed
```

With one bucket for all three servers the client is back to 109.

## More in the code

The slides leave these out. The tests cover them.

* **A burst, then a wait.** A full bucket lets 10 requests through at once. The eleventh is rejected, and `RetryAfter` says how long until the next token: 100ms. Half a second later, 5 tokens are back. See `TestBurstThenRefill`.
* **An idle client does not save up.** The bucket never holds more than its size, however long the client was quiet. See `TestBucketNeverHoldsMoreThanItsSize`.
* **Clients do not affect each other.** Each client has its own bucket, so one client flooding the server does not get another client rejected. See `TestClientsAreIsolated`.

## Sharing the bucket or splitting the limit

There are two ways to make several servers enforce one limit.

* **Share the bucket.** Every server asks one store. The limit is exact, and it costs a network call on every request.
* **Split the limit.** Each of the three servers enforces a third of it. Nothing is shared, but it only adds up while traffic is spread evenly. A client whose requests all land on one server gets a third of what it is allowed.

A limit that has to hold exactly needs the shared bucket. A rough limit that only protects the servers can be split.

## What is simplified

* **Simulated clock.** Time advances 1ms per loop step instead of waiting. The result is the same on every run. It also means the numbers describe this model, not a benchmark of a real limiter.
* **The shared bucket is a Go object.** A real one is a network call away. It adds latency to every request and it can fail, and then the servers have to decide whether to let requests through or reject them. The simulation has none of that.
* **Round robin is perfectly even.** That is why each server sees a third of the traffic. Real traffic is less tidy.
* **The bucket starts full, and every request costs one token.**
* **Buckets are never removed.** A real limiter drops the buckets of clients that have gone quiet.
