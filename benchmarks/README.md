# Benchmarking

Run from the repository root:

```sh
go test ./lru ./lfu -bench . -benchmem
```

Available benchmarks include LRU hit lookup, LRU insert/eviction, and LFU hit lookup. Record the Go version, operating system, CPU, command, and complete output in the final report. Benchmark values depend on the machine and must not be presented as universal constants.

## Recorded benchmark results

Machine: Intel(R) Core(TM) i5-1235U
Operating system: Windows amd64
Go version: go1.27.5
Command: `go test ./lru ./lfu -bench .`

Results:

| Benchmark | Result |
|---|---:|
| BenchmarkLRUGetHit | 35.61 ns/op |
| BenchmarkLRUPutEvict | 98.30 ns/op |
| BenchmarkLFUGetHit | 50.76 ns/op |

Both benchmark packages completed successfully (`PASS`).

These measurements are specific to the machine and environment above.
They are provided for reproducibility and comparison, not as universal
performance guarantees. Re-run the benchmarks on the submission machine
if its hardware or Go environment changes.
