# LRU Cache Library — Go

A cache library implemented from scratch in **Go 1.20+**, with two replacement policies:
- **LRU (Least Recently Used):** evicts the entry that has gone unused for the longest time.
- **LFU (Least Frequently Used):** evicts the entry with the lowest access frequency; ties are resolved using LRU order.

The project uses only the Go standard library. No third-party package implements either cache algorithm.

## Project structure

```text
LRU-Cache-Go-Enhanced/
├── lru/
│   ├── cache.go          # LRU cache, public API, statistics, invariant validation
│   ├── list.go           # Hand-built doubly linked list
│   ├── safe.go           # Mutex-protected concurrent wrapper
│   └── cache_test.go     # Unit tests, concurrency test, benchmarks
├── lfu/
│   ├── cache.go          # LFU cache with LRU tie-breaking
│   └── cache_test.go     # LFU tests and benchmarks
├── cmd/demo/main.go      # Interactive terminal application
├── docs/
│   └── STUDY_GUIDE_AR.md # Arabic explanation and viva preparation
├── go.mod
└── README.md
```

## LRU design

LRU combines:
1. A Go map from key to node pointer: average O(1) lookup.
2. A custom doubly linked list: front is LRU and back is MRU.

A successful `Get` moves its node to the back. Updating an existing key also makes it MRU. Inserting a new key into a full cache removes the front node from both structures before inserting the new node.

## LFU design (bonus algorithm)

LFU stores:
1. A map from key to node.
2. A map from access frequency to a doubly linked bucket.
3. `minFreq`, the smallest frequency currently present.

Each frequency bucket preserves recency from oldest to newest. Therefore eviction chooses the oldest node in the minimum-frequency bucket. This gives average O(1) `Get`, `Put`, and `Remove` operations (excluding diagnostic snapshots/validation). Updating an existing key counts as an access and increases its frequency.

## Features

- Generic keys and values (`K comparable`, `V any`).
- LRU and LFU replacement policies.
- LRU tie-breaking within LFU frequency groups.
- `Get`, `Put`, `Peek`, `Contains`, `Remove`, `RemoveOldest`.
- Runtime `Resize` with correct eviction.
- `Keys` / `Items` snapshots.
- Hit, miss, eviction counters and hit-rate percentage.
- `Validate` methods for internal data-structure invariants.
- `SafeCache` wrapper protected by `sync.RWMutex`.
- Interactive CLI demo.
- Unit tests, concurrency test, and benchmarks.

## Complexity

| Operation | LRU | LFU |
|---|---:|---:|
| Get | O(1) average | O(1) average |
| Put | O(1) average | O(1) average |
| Remove | O(1) average | O(1) average |
| Peek / Contains | O(1) average | O(1) average |
| Resize | O(k), k = evicted entries | O(k), k = evicted entries |
| Items / Keys | O(n) | O(n log n) for frequency ordering |
| Validate | O(n) | O(n) |

`SafeCache` adds mutex synchronization overhead. The base `lru.Cache` and `lfu.Cache` are not safe for concurrent use.

## Requirements

- Go 1.20 or newer.
- No external dependencies.

## Run from the project root

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
go run ./cmd/demo
```

Run benchmarks:

```bash
go test ./lru ./lfu -bench . -benchmem
```

## Interactive demo commands

```text
put <key> <value>
get <key>
peek <key>
delete <key>
resize <capacity>
list
stats
clear
compare
help
exit
```

## Test coverage

Latest local verification in this build environment: **LRU 93.2% statement coverage** and **LFU 89.7% statement coverage**. Both packages pass `go test -race ./...`, `go vet ./...`, and `go build ./...`. The automated test suite contains 23 passing test cases.

Tests cover invalid capacity, insertion, update, retrieval, misses, zero values, recency order, eviction, removal from list positions, resize, clear, hit rate, generic types, repeated operations, concurrent use of `SafeCache`, LFU frequency ordering, LRU tie-breaking, and invariants.

## Academic explanation

The most important implementation detail is why a map alone is not enough: a map finds a key quickly, but it does not maintain recency order. The doubly linked list lets the program detach and reattach a known node in O(1). The map stores pointers to those exact nodes, avoiding a list search.

The LFU extension is a separate replacement policy, not a cosmetic UI feature. It demonstrates a different eviction strategy and supports a meaningful algorithm comparison.
