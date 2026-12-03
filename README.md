# Linkforge

A URL shortener with real-time click analytics, built incrementally as the course project for **Golang for developers**.

The design is specified in the project TDD; this repository is the skeleton it describes.

## Current state

**Skeleton only.** Every seam in the architecture exists as an interface with a Null Object implementation that satisfies it and does nothing. Nothing is wired together and no behaviour is implemented yet — each milestone replaces one set of `Noop*` types with real ones.

Each file declares exactly one interface alongside its no-op implementation, so the compile-time contract and its placeholder stay together. Types shared by several interfaces live in the package's `model.go`.

## Layout

```
cmd/      linkforge         service binary — prints its version, nothing more
          linkctl           operator CLI   — prints its version, nothing more

pkg/                        reusable libraries — a separate Go module
  shortid/  Generator       collision-resistant code issuing           M4
  cache/    Cache[K,V]      bounded cache on the redirect hot path     M4

internal/                   application code
  base62/                   base62 encode/decode                       M1
  store/                    in-memory link store                       M1
  link/     Store           link persistence, declared by its consumer M1 / M7
            Shortener       the domain service behind every transport  M2
  click/    Ingester        non-blocking submission from the hot path  M5
            Store           append-only raw event persistence          M7
            Aggregator      time series and top-N queries              M5
            Publisher       fan-out to live WebSocket subscribers      M9
  auth/     Issuer          access token minting                       M9
            Verifier        token validation for middleware            M9
            UserStore       account persistence                        M7
  transport/Server          uniform listener lifecycle                 M6 / M8
  config/   Loader          environment-only configuration             M3
  observability/Metrics     counters and histograms                    M10
```

The `pkg/` tree is a second module so that reusable libraries stay free of any dependency on application code; `go.work` ties the two together for local development.

## Design rules

These hold for every milestone.

1. **Interfaces are declared by the consumer.** `link.Store` lives in `internal/link` because the shortener is what needs it — not beside any implementation. Constructors return concrete types.
2. **The dependency arrow points inwards.** `internal/link` and `internal/click` may not import a transport or a storage package.
3. **Analytics never blocks a redirect.** `Ingester.Submit` drops events under saturation rather than applying backpressure.
4. **Every listener shares one lifecycle contract**, which is what makes a single coordinated graceful shutdown possible.

## Shortener
The Shortener interface provides an API for managing shortened URLs. It allows users to create short links with optional custom aliases and expiration dates, resolve short codes to their original URLs, and delete links. It also supports listing links owned by a specific user with cursor-based pagination.

## Complexity

Let:
- `n` be the number of items stored in the LRU cache;
- `L` be the length of a word or prefix;
- `k` be the number of words returned by `WithPrefix`;
- `N` be the size of the TopK heap.

| Structure | Operation | Average time | Worst-case time |
|:--|:--|:--|:--|
| LRU | Get | O(1) | O(n) |
| LRU | Put | O(1) | O(n) |
| trie | Insert | O(L) | O(L) |
| trie | WithPrefix | O(L + V) | O(L + V) |
| topk | Add | O(log N) | O(log N) |
| topk | Result | O(N log N) | O(N log N) |

Here, `V` is the number of trie nodes visited while collecting the matching words. It depends on the structure of the matching subtree and is not necessarily equal to `k`.

LRU.Get remains O(1) on average even though it moves an entry, because moving an element in a doubly linked list takes constant time. A hash map provides O(1) average lookup of the list element, while the doubly linked list allows it to be moved to the front without searching.

## Concurrency

- `Counters` has a single owner goroutine that exclusively owns and modifies the counters data.
- Other goroutines communicate with the owner through request and response channels.
- `Pipeline` uses an `RWMutex` to protect its lifecycle state (`started`, `closed`) and coordinate access to the queue.
- `Submit` takes the read lock because it only checks the state and attempts a non-blocking send; multiple submissions can proceed concurrently.
- `Shutdown` takes the write lock, preventing concurrent submissions while it marks the pipeline as closed and closes the queue.
- Only `Shutdown` closes the queue, ensuring it is closed exactly once and never while a submission is sending.
- Shutdown first stops accepting new events, then closes the queue, waits for workers to drain and flush their batches, and cancels the pipeline context if the caller's context expires.

## Environment variables
Environment Variables

| Variable | Field | Default | Validation Rule |
| :--- | :--- | :--- | :--- |
| `LF_HTTP_ADDR` | `HTTPAddr` | `:8080` | Valid `host:port` address; port 1–65535 |
| `LF_ADMIN_ADDR` | `AdminAddr` | `127.0.0.1:6060` | Valid `host:port` address; port 1–65535 |
| `LF_TCP_ADDR` | `TCPAddr` | `:7070` | Valid `host:port` address; port 1–65535 |
| `LF_PG_DSN` | `PGDSN` | Required | Must not be empty |
| `LF_MONGO_URI` | `MongoURI` | Required | Must not be empty |
| `LF_JWT_SECRET` | `JWTSecret` | Required | At least 32 bytes |
| `LF_CACHE_SIZE` | `CacheSize` | `100000` | Integer greater than 0 |
| `LF_LOG_LEVEL` | `LogLevel` | `info` | `debug`, `info`, `warn`, or `error` (case-insensitive) |

## Usage
Import
```
linkctl import -in targets.txt -db links.jsonl
```
Export
```
linkctl export -db links.jsonl
```

## Working on it

```bash
make            # vet, lint and test — the same gates CI runs
make build
make test
make cover
make bench
make tidy
```

Requires Go 1.25+. Linting uses [golangci-lint](https://golangci-lint.run) (`brew install golangci-lint`).

## Milestones

| # | Lessons | Scope |
|---|---|---|
| M0 | 1 | Toolchain, module layout, CI |
| M1 | 2–3 | base62 codec, `Link` model, in-memory store |
| M2 | 4–5 | Methods, interfaces, generics, error values |
| M3 | 6–7 | Files and `context`, CLI, `slog`, tests |
| M4 | 8–9 | Own hash table, LRU, trie, top-N heap |
| M5 | 10–11 | Ingestion pipeline, worker pool, synchronisation |
| M6 | 12–13 | TCP resolver, graceful shutdown, Docker |
| M7 | 14 | PostgreSQL and MongoDB stores |
| M8 | 15–16 | `net/http` first, then a framework; REST and Swagger |
| M9 | 17–19 | Validation, JWT and middleware, WebSockets |
| M10 | 20–21 | Production hardening and project defence |
