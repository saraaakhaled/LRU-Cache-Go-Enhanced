# Benchmarking

Run from the repository root:

```sh
go test ./lru ./lfu -bench . -benchmem
```

Available benchmarks include LRU hit lookup, LRU insert/eviction, and LFU hit lookup. Record the Go version, operating system, CPU, command, and complete output in the final report. Benchmark values depend on the machine and must not be presented as universal constants.
