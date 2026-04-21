# ratekit

Tiny rate-limit primitives for Go. No deps, pure stdlib.

Two algorithms, same API:

- `TokenBucket` — capacity + refill rate
- `SlidingWindow` — sliding log of timestamps

Both are safe for concurrent use.

## install

```bash
go get github.com/TipoKrewaz/ratekit
```

## token bucket

```go
b := ratekit.NewTokenBucket(10, 1) // cap 10, refill 1/sec
if b.Allow() {
    // process
}

b.AllowN(3) // tries to take 3 at once
```

## sliding window

```go
w := ratekit.NewSlidingWindow(100, time.Minute) // 100 req / min
if w.Allow() {
    // process
}
```

## http middleware (per-ip)

See `example/main.go` — wraps `http.Handler`, sends `429 Too Many Requests`
with `Retry-After`, GCs inactive IPs once a minute.

```bash
go run ./example
curl -i localhost:8080/      # 200 x10, then 429
```

## test / bench

```bash
make test
make bench
```

## notes

- `SlidingWindow` uses O(limit) memory per instance — careful if you keep
  one per user/IP and have millions of keys. Fall back to Redis ZSET or
  probabilistic counters for that scale.
- `TokenBucket` has O(1) memory per instance regardless of rate.
- No distributed version here on purpose. For cross-node limits wrap
  this with Redis INCR + EXPIRE or use a dedicated service.
