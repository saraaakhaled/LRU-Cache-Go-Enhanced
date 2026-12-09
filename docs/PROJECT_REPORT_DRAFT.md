# Project Report Draft — Cache Management Library

> Complete the bracketed team/course fields and replace the testing environment with the team's own machine details before submission. This draft intentionally does not invent team member names, IDs, approval, or benchmark results.

## Title page
- Project title: LRU Cache Library and Cache Studio
- Project number: [insert]
- Course / instructor / semester: [insert]
- Team members and IDs: [insert]
- Team size approval (if applicable): [attach instructor approval]
- Responsibilities: [assign implementation, testing, GUI, documentation, and integration roles]

## 1. Overview
The system is a generic in-memory cache library that demonstrates cache replacement strategies. Its primary policy is Least Recently Used (LRU). A second policy, Least Frequently Used (LFU), is included for algorithmic comparison. Cache Studio is a local graphical client that exercises the same Go implementations through a localhost HTTP API.

## 2. Scope and requirements
Implemented: generic key/value cache APIs; LRU and LFU eviction; capacity changes; lookup, insert/update, remove and clear operations; hit/miss/eviction statistics; workload replay; policy comparison; console demonstration; browser GUI; automated tests; build and CI configuration.

Out of scope: persistent storage across application restarts, distributed caching, network exposure beyond localhost, and production-grade cache expiration/TTL. These are possible future extensions, not claimed completed features.

## 3. Architecture
- `lru`: generic LRU cache, map index, custom doubly linked list, mutex protection, statistics and invariant validation.
- `internal/dlist`: generic doubly linked list used by the LRU implementation.
- `lfu`: frequency buckets, key index, and LRU tie-breaking within each frequency.
- `cmd/demo`: interactive console demonstration.
- `cmd/gui`: local HTTP server, API handlers, and embedded static UI assets.
- `cmd/gui/web`: HTML/CSS/JavaScript presentation layer. Cache algorithms are executed by Go, not JavaScript.

## 4. Algorithms and complexity
### LRU
A hash map locates each node in average O(1). The custom doubly linked list stores recency order. A successful `Get` moves its node to the back (MRU). A new insertion at capacity removes the front node (LRU). `Get`, `Put`, and `Remove` are average O(1); `Snapshot` and `Validate` are O(n). Resizing is O(k), where k is the number of evicted entries.

### LFU
A key map points to nodes grouped in frequency buckets. A successful `Get` moves a node from frequency f to f+1. The minimum-frequency tracker identifies the eviction bucket. Within a frequency bucket, insertion order is maintained so the least recently used item breaks ties. Frequency bucket lookup and node movement are O(1) average; removing the minimum-frequency bucket from the tracker is maintained as part of the cache operations.

## 5. GUI operation
Run `RUN-GUI.bat` on Windows or `go run ./cmd/gui`. The application listens on `127.0.0.1:8080`. The dashboard displays occupancy, hit rate, hits, evictions, a live item view, and recent events. The user can select LRU or LFU, insert/update, get, remove, clear, resize, compare policies on a fixed sequence, or submit a custom comma-separated trace. The policy switch starts a fresh cache workspace to avoid mixing statistics across algorithms.

## 6. Testing and evaluation
Reproducible commands:
```sh
go test ./...
go test -race ./...
go vet ./...
go build ./...
go test ./lru ./lfu -bench . -benchmem
```
Tests include LRU eviction ordering, updates, resizing, statistics, concurrent access, invalid capacity, linked-list operations, LFU frequency-gap handling, LFU tie-breaking, peek semantics, and resize/clear behavior. Record the actual command outputs and environment below after running on the submission machine.

- OS / version: [insert]
- Go version: [insert]
- CPU / memory: [insert]
- Test output: [paste actual output]
- Race-detector output: [paste actual output; note if unavailable]
- Benchmark output: [paste actual output; do not invent]
- GUI screenshots: [insert screenshots]

## 7. Build and run
Prerequisite: Go 1.20+. No third-party Go modules are required. Extract the source, run `go test ./...`, then run `go run ./cmd/gui` or `go run ./cmd/demo`. Windows users can use the supplied batch files. See the root README for complete instructions.

## 8. Limitations and future work
The GUI is a local browser interface, not a native desktop executable. Cache contents are in-memory and are lost when the process exits. Future work may include TTL expiration, persistence, ARC/2Q policies, configurable workload distributions, and more extensive comparative performance analysis.

## 9. References
- Go language specification: https://go.dev/ref/spec
- Go `sync` package documentation: https://pkg.go.dev/sync
- Go `net/http` package documentation: https://pkg.go.dev/net/http
- [Add any additional references used by the team]

## Appendix: team responsibility matrix
| Workstream | Assigned member(s) | Evidence |
|---|---|---|
| LRU core and data structure | [insert] | commits / code review |
| LFU algorithm | [insert] | commits / tests |
| GUI and API integration | [insert] | commits / screenshots |
| Testing and benchmarks | [insert] | test logs / benchmark output |
| Documentation and presentation | [insert] | report / slides |
