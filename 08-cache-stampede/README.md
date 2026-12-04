# Cache Stampede

Part 08 of Distributed Systems Simplified.

Part 05 put a cache in front of a slow database, and every cached value expires. This project looks at the moment right after a popular one does. It builds the cache-aside read in Go, runs it on a quiet key and on a hot key, and then adds one loader per key.

## The idea

When a hot key expires, one request should fetch it and the rest should wait for that answer.

## The concepts

1. **Cache-aside.** A request reads the cache first. On a miss it asks the database and puts the answer in the cache. This is the read from Part 05.

2. **The gap.** A value has a time to live. When it expires, the fresh value is one database read away. Every request that arrives before it is back finds the cache empty and misses.

3. **The stampede.** On a quiet key the gap is empty: the next request comes after the answer is back. On a hot key the gap fills up, and every miss in it starts its own query for the same value. One query was enough.

4. **One loader per key.** The first miss starts the query. A miss for a key whose query is already running joins it and waits for its answer. Go calls this pattern single flight. Nobody waits longer than before: the first miss had to wait for that query anyway, and everyone who joined it arrived later.

## How the code maps to the concepts

| Concept | Code |
| :--- | :--- |
| Cache with a time to live | `Cache` in `cache.go`. A value is fresh while the time is before its expiry. |
| A database that takes 50ms | `Database` in `database.go`. `Start` begins a query, `Finished` returns the ones whose answer is back. It counts the queries and the most running at once. |
| Cache-aside read | `Server.Fetch` in `server.go`. `Server.Finish` saves the value when a query returns and answers every request waiting on it. |
| One loader per key | `Loader` in `loader.go`. With `onePerKey` off, every miss starts a query. With it on, a miss joins the query already running for its key. |
| The clock and the scenarios | `simulate` and `RunAll` in `simulation.go`. |

The whole difference between scenario 2 and scenario 3 is the two `if l.onePerKey` blocks in `Load`:

```go
func (l *Loader) Load(key string, req *Request, now time.Duration) {
	if l.onePerKey {
		if q, running := l.running[key]; running {
			q.For = append(q.For, req)
			l.Waited++
			return
		}
	}
	q := l.db.Start(key, now, req)
	if l.onePerKey {
		l.running[key] = q
	}
}
```

### Files

* `cache.go`: a value and an expiry time per key.
* `database.go`: reads that take a fixed time, and the counts.
* `loader.go`: starts a query, or joins the one already running.
* `server.go`: the cache-aside read.
* `simulation.go`: the simulated clock and the three scenarios.
* `stampede_test.go`: tests.
* `out.txt`: the output of `go run .`, saved as is.

## How to run

```bash
cd 08-cache-stampede
go run .
go test -race ./...
```

## The scenarios

Every database read takes 50ms. A cached value lives for 1 second. The run lasts 2 seconds and the key is in the cache when it starts, so it expires once, in the middle. The same expiry happens three times. All output below is copied from `out.txt`.

### 1. A quiet key

```text
[Setup] quiet key: 1 request every 100ms (10 a second)
[Setup] DB read 50ms | key expires 1s into a 2s run

[Result]
   Requests:   20 | from cache:   19 | missed:  1
   DB queries:  1 | most at once:  1
   The miss was answered 50ms after the key expired.
```

The request at 1 second misses and asks the database. The answer is back 50ms later, before the next request arrives. One expiry, one query.

### 2. A hot key

```text
[Setup] hot key: 1 request every 1ms (1000 a second)
[Setup] same DB, same expiry, same run

[Result]
   Requests: 2000 | from cache: 1950 | missed: 50
   DB queries: 50 | most at once: 50
   49 of those 50 queries fetched a value already on its way.
   The last miss was answered 99ms after the key expired.
```

The same code and the same expiry. Every request in the 50ms before the fresh value is back misses, and each one starts its own query. All of them run at once, and all of them fetch the same value. The last one to miss started its query last, so it waited a full read after that.

### 3. A hot key, one loader per key

```text
[Setup] hot key, one loader per key
[Setup] same traffic, same DB, same expiry, same run

[Result]
   Requests: 2000 | from cache: 1950 | missed: 50
   DB queries:  1 | most at once:  1
   The other 49 misses waited for that one query.
   The last miss was answered 50ms after the key expired.
```

The same requests miss. The first one asks the database and the others join its query. When it returns, all of them are answered at the same moment.

## More in the code

The slides leave these out. The tests cover them.

* **The size of the pile.** Without protection, the queries per expiry are the requests that arrive during one database read: the read time divided by the time between requests. With one request every 2ms it is 25, with one every 10ms it is 5. A slower database or a busier key makes it bigger. See `TestPileFollowsTrafficAndReadTime`.
* **Nobody waits longer.** With one loader, every request that missed is answered the moment the one query returns, and none waits longer than one database read. See `TestWaitersAreAnsweredTogether`.
* **One loader per key, not per cache.** Two hot keys that expire in the same step get one query each. The two queries run side by side, and neither key waits for the other. See `TestOneLoaderPerKeyNotPerCache`.
* **No query while the value is fresh.** Before the expiry, every request is served from the cache. See `TestNoQueryWhileFresh`.

A cold cache is the same problem. After a restart or a deploy every key is missing at once, and every hot key gets its own pile.

## Other names

The same thing is also called a thundering herd or dog-piling. Letting one request fetch for all of them is also called request coalescing.

## Other answers

One loader per key is not the only answer, and the others can be combined with it.

* **Spread the expiry times.** Give each key a slightly different time to live, so keys that were stored together do not all expire together.
* **Refresh before the expiry.** Fetch the fresh value shortly before the old one runs out, so there is no gap at all. Only keys that are being read need it.
* **Serve the old value while fetching.** Keep the expired value for a short while and hand it out while one request fetches the new one. Readers get a slightly stale answer instead of waiting.

## What is simplified

* **Simulated clock, no goroutines.** Requests and query results are events on a clock that advances 1ms per step, which is what makes the counts exact. A real loader guards its map with a lock and parks the waiting goroutines. Go has this as `golang.org/x/sync/singleflight`. The numbers describe this model, not a benchmark.
* **The database always takes 50ms.** A real one slows down when 50 identical queries arrive together, which makes the gap longer and the pile bigger. The simulation understates the stampede.
* **One server.** With several servers, each has its own loader and sends its own query.
* **One key, evenly spaced requests,** and the key is in the cache when the run starts.
* **The query never fails.** If it did, everyone waiting on it would fail with it. That is Part 09.
* **The cache has no size limit.** Part 05's eviction is left out.
