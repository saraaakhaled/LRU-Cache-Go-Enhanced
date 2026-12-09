# Architecture

```mermaid
flowchart TD
    U[User] -->|Console commands| D[cmd/demo]
    U -->|Browser interaction| W[Cache Studio Web UI]
    W -->|HTTP JSON on localhost| H[Go HTTP API]
    H -->|LRU policy| L[lru.Cache]
    H -->|LFU policy| F[lfu.Cache]
    L --> M[Hash Map]
    L --> DL[Custom Doubly Linked List]
    F --> FM[Key-to-node Map]
    F --> FB[Ordered Frequency Buckets]
    FB --> TB[LRU order inside each frequency]
    D --> L
    T[go test ./...] --> L
    T --> F
    T --> DL
```

## Request flow
1. The browser collects a user operation and sends JSON to the local Go HTTP API.
2. The API validates the operation and selected policy.
3. The API calls the actual `lru.Cache` or `lfu.Cache` methods.
4. The Go cache updates its in-memory data structures under a mutex.
5. The API returns a JSON snapshot and counters; the browser renders the new state.

## LRU data structure
- `map[K]*dlist.Node[entry[K,V]]` gives average O(1) node lookup.
- `dlist.List[entry[K,V]]` stores least-to-most-recent order.
- The front is evicted; the back is most recently used.

## LFU data structure
- `map[K]*node[K,V]` gives average O(1) key lookup.
- `map[frequency]*bucket` finds a frequency bucket.
- `freqOrder` is a doubly linked list of non-empty buckets in increasing frequency order.
- Each bucket has a doubly linked list of entries in least-to-most-recent order, which breaks frequency ties.
- The front of `freqOrder` is the minimum frequency, so eviction does not scan all buckets.
