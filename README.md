# Distributed Systems Simplified

[![CI](https://github.com/NivRave/Distributed-Systems-Simplified/actions/workflows/ci.yml/badge.svg)](https://github.com/NivRave/Distributed-Systems-Simplified/actions/workflows/ci.yml)
[![Go 1.23+](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Distributed systems concepts, one per part, each with a runnable Go simulation
and a LinkedIn carousel.

Each part takes one idea, such as replication or load balancing, and builds a
small Go program that shows how it behaves and where it falls short. The
programs use only the Go standard library and print their results to the
terminal.

## Contents

- [Parts](#parts)
- [Getting started](#getting-started)
- [Repository layout](#repository-layout)
- [Roadmap](#roadmap)
- [Contributing](#contributing)
- [Author](#author)
- [License](#license)

## Parts

| Part | Topic | What the simulation shows | Slides | LinkedIn post |
| :-: | :-- | :-- | :-: | :-: |
| 01 | [Read Replication](01-read-replication/) | A leader copies each write to its followers. A read from a follower can be stale until the copy arrives. | [PDF](01-read-replication/slides.pdf) | |
| 02 | [Sharding](02-sharding/) | A router hashes each key to one shard, so data and writes are spread across servers. | [PDF](02-sharding/slides.pdf) | |
| 03 | [Consistent Hashing](03-consistent-hashing/) | Keys and nodes share a hash ring. Adding a fourth node moved 459 of 2000 keys. | [PDF](03-consistent-hashing/slides.pdf) | |
| 04 | [CAP Theorem](04-cap-theorem/) | During a network partition, a CP node rejects writes to stay consistent and an AP node accepts them to stay available. | [PDF](04-cap-theorem/slides.pdf) | |
| 05 | [Distributed Caching](05-distributed-caching/) | An in-memory cache with LRU eviction and TTL expiry serves repeated reads without going to the database. | [PDF](05-distributed-caching/slides.pdf) | |
| 06 | [Load Balancing](06-load-balancing/) | Round robin with health probes. A crash goes unnoticed until the next probe: 167 of 500 requests failed in that window. | [PDF](06-load-balancing/slides.pdf) | |
| 07 | [Rate Limiting](07-rate-limiting/) | A token bucket per client. With a bucket on each of three servers, a client got 327 requests through where the limit allowed 109. One shared bucket brought it back to 109. | [PDF](07-rate-limiting/slides.pdf) | |
| 08 | [Cache Stampede](08-cache-stampede/) | A hot key expires and, for the 50 ms the database needs, every request asks it for the same value: 50 queries where one was enough. With one loader per key, the database gets one. | [PDF](08-cache-stampede/slides.pdf) | |

## Getting started

Requires [Go](https://go.dev/dl/) 1.23 or later. Each part is a separate Go
module with no external dependencies.

```bash
git clone https://github.com/NivRave/Distributed-Systems-Simplified.git
cd Distributed-Systems-Simplified/07-rate-limiting

go run .        # run the simulation
go test ./...   # run the tests
```

Each part's README explains the idea and walks through the output. Where a part
has an `out.txt`, it is the unedited output of `go run .`, and every number in
that part's README and slides comes from it.

## Repository layout

```text
.
├── 01-read-replication/
│   ├── README.md        the idea, how to run it, sample output
│   ├── go.mod
│   ├── *.go             the simulation
│   ├── *_test.go        tests
│   ├── out.txt          saved output of `go run .`
│   └── slides.pdf       the LinkedIn carousel
├── 02-sharding/
├── ...
├── 08-cache-stampede/
├── slides/              templates, fonts and build script for the carousels
├── .github/workflows/   CI: go vet, go build and go test for every part
├── CONVENTIONS.md       rules for folders, files, numbers and slides
└── LICENSE
```

Parts 01 to 05 were written before the conventions and do not all have tests
or an `out.txt` yet. See [CONVENTIONS.md](CONVENTIONS.md) for details.

## Roadmap

The series is planned as 20 parts, in five phases and a closing part. Parts
01 to 04 cover phase 1, storing and scaling data, and parts 05 to 08 cover
phase 2, performance and traffic. The remaining topics:

| Part | Topic | Phase | Status |
| :-: | :-- | :-- | :-- |
| 09 | Timeouts and retries | 3. Failures between services | Planned |
| 10 | Circuit breaker | 3. Failures between services | Planned |
| 11 | Idempotency | 3. Failures between services | Planned |
| 12 | API gateway | 3. Failures between services | Planned |
| 13 | Message queues | 4. Asynchronous work | Planned |
| 14 | Outbox | 4. Asynchronous work | Planned |
| 15 | Saga | 4. Asynchronous work | Planned |
| 16 | Quorums | 5. Agreeing on the truth | Planned |
| 17 | Failover and split brain | 5. Agreeing on the truth | Planned |
| 18 | Distributed locks | 5. Agreeing on the truth | Planned |
| 19 | Clocks and ordering | 5. Agreeing on the truth | Planned |
| 20 | Tail latency and tracing | Closing | Planned |

## Contributing

New parts follow the checklist in
[CONVENTIONS.md](CONVENTIONS.md#adding-a-part). CI runs `go vet`, `go build`
and `go test` for every part on each push and pull request.

## Author

**Niv Rave**

- LinkedIn: [linkedin.com/in/niv-rave](https://www.linkedin.com/in/niv-rave/)
- Email: [nivikr@gmail.com](mailto:nivikr@gmail.com)

## License

Released under the [MIT License](LICENSE).
