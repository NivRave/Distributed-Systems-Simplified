# Distributed Systems Simplified

A series on distributed systems, one idea per part. Each part is a small Go
program that simulates the idea and prints what happens, plus the LinkedIn
carousel that explains it.

Author: Niv Rave ([LinkedIn](https://www.linkedin.com/in/niv-rave/), nivikr@gmail.com)

## Parts

| # | Topic | The idea in one line | Code | Slides | LinkedIn post |
| :-- | :-- | :-- | :-- | :-- | :-- |
| 01 | Read Replication | One leader takes the writes and copies them to followers that serve reads, so a read can be stale until the copy arrives. | [01-read-replication](01-read-replication/) | [slides.pdf](01-read-replication/slides.pdf) | |
| 02 | Sharding | A router hashes each key to one of several shards, so the data and the writes are split across servers. | [02-sharding](02-sharding/) | [slides.pdf](02-sharding/slides.pdf) | |
| 03 | Consistent Hashing | Keys and nodes sit on a hash ring, so adding a fourth node moved 459 of 2000 keys instead of most of them. | [03-consistent-hashing](03-consistent-hashing/) | [slides.pdf](03-consistent-hashing/slides.pdf) | |
| 04 | CAP Theorem | When the network splits, a node either rejects writes to stay consistent or accepts them to stay available. | [04-cap-theorem](04-cap-theorem/) | [slides.pdf](04-cap-theorem/slides.pdf) | |
| 05 | Distributed Caching | An in-memory cache with LRU eviction and expiry answers repeated reads without going to the database. | [05-distributed-caching](05-distributed-caching/) | [slides.pdf](05-distributed-caching/slides.pdf) | |
| 06 | Load Balancing | Round robin with health probes; a crash goes unnoticed until the next probe, and 167 of 500 requests failed in that window. | [06-load-balancing](06-load-balancing/) | [slides.pdf](06-load-balancing/slides.pdf) | |

## Run a part

You need Go 1.23 or later. Each part is its own Go module.

```bash
cd 06-load-balancing
go run .        # run the simulation
go test ./...   # run the tests, where the part has them
```

Where a part has an `out.txt`, it is the unedited output of `go run .`, and the
numbers in that part's README and slides come from it.

## Roadmap

| # | Topic | Phase | Status |
| :-- | :-- | :-- | :-- |
| 01 | Read replication | 1. Storing and scaling data | done |
| 02 | Sharding | 1. Storing and scaling data | done |
| 03 | Consistent hashing | 1. Storing and scaling data | done |
| 04 | CAP theorem | 1. Storing and scaling data | done |
| 05 | Distributed caching | 2. Performance and traffic | done |
| 06 | Load balancing and health checks | 2. Performance and traffic | done |
| 07 | Rate limiting (token bucket) | 2. Performance and traffic | planned |
| 08 | Circuit breaker | 3. Handling failures between services | planned |
| 09 | API gateway and middleware | 3. Handling failures between services | planned |
| 10 | Idempotency and retries | 3. Handling failures between services | planned |
| 11 | Message queues (pub/sub) | 4. Asynchronous work | planned |
| 12 | Saga pattern | 4. Asynchronous work | planned |
| 13 | Distributed tracing | 4. Asynchronous work | planned |

## Repo layout

Every part lives in a numbered folder (`NN-topic/`) with its README, Go code,
saved output and slides. `slides/` holds the source and build script for the
slide images. [CONVENTIONS.md](CONVENTIONS.md) has the rules and the checklist
for adding a part.

## License

MIT, see [LICENSE](LICENSE).
