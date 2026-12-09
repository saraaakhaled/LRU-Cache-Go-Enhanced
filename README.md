# Cache Studio — LRU Cache Library (Go)

A Go reimplementation of the supplied LRU Cache Library, with its core data-structure concept, console demo, GUI client, and automated tests. The project also includes an LFU replacement policy, reproducible policy comparison, custom workload simulation, benchmarks, concurrency checks, and a study guide.

## Requirements
- Go 1.20 or newer (Go 1.23+ recommended).
- No third-party Go modules are required.
- Windows: PowerShell and a browser for the GUI. The GUI server binds to `127.0.0.1` only.

## Run on Windows
1. Extract the ZIP to a normal folder (for example, Desktop).
2. Double-click `RUN-GUI.bat` for Cache Studio.
3. Double-click `RUN-DEMO.bat` for the interactive terminal demonstration.
4. Double-click `RUN-TESTS.bat` to run automated tests and static checks.

The GUI opens at <http://127.0.0.1:8080>. Keep its server terminal open. Press Ctrl+C in that terminal to stop it. If port 8080 is busy, close the other local service or run `set CACHE_STUDIO_PORT=8081` before starting `go run ./cmd/gui`, then visit port 8081.

## Run from a terminal
```sh
go run ./cmd/gui
go run ./cmd/demo
go test ./...
go test -race ./...   # race detector needs CGO and a C compiler
 go vet ./...
go build ./...
go test ./lru ./lfu -bench .
```

## Project structure
```text
.
├── cmd/
│   ├── demo/             # Interactive console demo
│   └── gui/              # Go HTTP server + embedded browser UI
│       └── web/          # HTML, CSS, JavaScript
├── internal/dlist/       # Custom generic doubly linked list for LRU
├── lru/                  # Generic LRU implementation and tests
├── lfu/                  # Generic LFU implementation and tests
├── docs/                 # Study guide, architecture, and report draft
├── benchmarks/           # Benchmark instructions
└── .github/workflows/    # GitHub Actions CI
```

## Implemented functionality
### LRU core
- Generic key/value types (`K comparable`, `V any`).
- Hash map + custom doubly linked list; front is least-recently-used, back is most-recently-used.
- `Get`, `Peek`, `Put`, `Remove`, `RemoveOldest`, `Contains`, `Clear`, `Resize`, `Snapshot`, `Stats`, `HitRate`, and `Validate`.
- Mutex-protected operations for safe concurrent use.
- Average O(1) lookup, insertion/update, and deletion; resizing is O(number of entries evicted); snapshots and invariant validation are O(n).

### LFU core
- Frequency buckets and a key-to-node map.
- Evicts the lowest-frequency item; ties are resolved by least-recently-used order inside the frequency bucket.
- `Get`, `Peek`, `Put`, `Remove`, `Contains`, `Clear`, `Resize`, `Snapshot`, `Stats`, `HitRate`, and `Validate`.

### Cache Studio GUI
- Dashboard: occupancy, hits, hit rate, evictions, and uptime.
- Live LRU or LFU policy selection (switching policy starts a clean workspace so results are not mixed).
- Insert/update, Get, Remove, Clear, and resize controls; Peek is available in LRU mode.
- Memory visualization and recent activity log.
- Reproducible LRU-vs-LFU comparison and user-defined access traces (up to 500 keys).
- Responsive dark interface; the frontend is embedded in the Go binary and requires no separate frontend build.

## Design and correctness notes
- The LRU implementation uses a custom doubly linked list (`internal/dlist`) rather than relying on a library list, making pointer updates directly inspectable during the viva.
- LRU `Get` changes recency and hit/miss counters. `Peek` does not.
- LFU `Get` increments frequency. For equal frequencies, the oldest item in that frequency bucket is evicted first.
- The comparison and workload simulator replay the same access trace independently against both policies. They are educational workload experiments, not universal performance claims.
- The GUI is a local browser-based control panel served by Go, not a native Windows desktop executable. The actual cache operations run in Go; JavaScript only sends requests and renders returned state.

## Tests and evaluation
Run `go test ./...`, `go vet ./...`, and `go build ./...`. The tests cover eviction order, updates, resize, statistics, invalid capacity, linked-list behavior, LFU frequency gaps and tie-breaking, and concurrent LRU access. Run `go test -race ./...` on a machine with CGO and a supported C compiler to check data races. Benchmarks are available with `go test ./lru ./lfu -bench .`.

## Limitations / items to complete before submission
- Add the final team member names, IDs, course information, and responsibility split to the report draft.
- Run and record benchmark results on the team's own machine; do not copy performance numbers from another environment.
- Capture GUI screenshots from the final submission build.
- If the team has 11 members, obtain the instructor's explicit approval and complete any additional tasks assigned by the instructor.
