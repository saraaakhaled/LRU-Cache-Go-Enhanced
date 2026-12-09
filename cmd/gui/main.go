// Cache Studio is a local GUI client for the real Go cache implementations.
package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"lru-cache-library/lfu"
	"lru-cache-library/lru"
)

//go:embed web/*
var assets embed.FS

type app struct {
	mu       sync.Mutex
	lru      *lru.Cache[string, string]
	lfu      *lfu.Cache[string, string]
	policy   string
	history  []event
	started  time.Time
	capacity int
}
type event struct {
	At     string `json:"at"`
	Action string `json:"action"`
	Key    string `json:"key,omitempty"`
	Detail string `json:"detail"`
	Kind   string `json:"kind"`
}
type payload struct {
	Action   string `json:"action"`
	Key      string `json:"key"`
	Value    string `json:"value"`
	Capacity int    `json:"capacity"`
	Policy   string `json:"policy"`
}
type viewItem struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Rank      int    `json:"rank"`
	Frequency uint64 `json:"frequency,omitempty"`
}

func main() {
	lfuCache, _ := lfu.New[string, string](5)
	a := &app{lru: lru.MustNew[string, string](5), lfu: lfuCache, capacity: 5, policy: "LRU", history: make([]event, 0), started: time.Now()}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/state", a.state)
	mux.HandleFunc("/api/action", a.action)
	mux.HandleFunc("/api/reset", a.reset)
	mux.HandleFunc("/api/policy", a.setPolicy)
	mux.HandleFunc("/api/compare", a.compare)
	mux.HandleFunc("/api/workload", a.workload)
	sub, err := fs.Sub(assets, "web")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))
	port := strings.TrimSpace(os.Getenv("CACHE_STUDIO_PORT"))
	if port == "" {
		port = "8080"
	}
	listener, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		log.Fatalf("Could not start Cache Studio on port %s: %v. Is that port already in use?", port, err)
	}
	log.Println("Cache Studio is ready: http://127.0.0.1:" + port)
	log.Println("This server listens on localhost only. Press Ctrl+C to stop.")
	log.Fatal(http.Serve(listener, mux))
}
func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
func method(w http.ResponseWriter, r *http.Request, want string) bool {
	if r.Method != want {
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
		return false
	}
	return true
}
func (a *app) add(action, key, detail, kind string) {
	a.history = append([]event{{time.Now().Format("15:04:05"), action, key, detail, kind}}, a.history...)
	if len(a.history) > 60 {
		a.history = a.history[:60]
	}
}
func (a *app) state(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "GET") {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	items := []viewItem{}
	var hits, misses, evictions uint64
	if a.policy == "LFU" {
		for _, x := range a.lfu.Snapshot() {
			items = append(items, viewItem{x.Key, x.Value, 0, x.Frequency})
		}
		s := a.lfu.Stats()
		hits, misses, evictions = s.Hits, s.Misses, s.Evictions
	} else {
		for _, x := range a.lru.Snapshot() {
			items = append(items, viewItem{x.Key, x.Value, x.Rank, 0})
		}
		s := a.lru.Stats()
		hits, misses, evictions = s.Hits, s.Misses, s.Evictions
	}
	rate := 0.0
	if hits+misses > 0 {
		rate = float64(hits) / float64(hits+misses) * 100
	}
	jsonOut(w, map[string]any{"items": items, "capacity": a.capacity, "length": len(items), "policy": a.policy, "stats": map[string]uint64{"hits": hits, "misses": misses, "evictions": evictions}, "hitRate": rate, "history": a.history, "uptime": time.Since(a.started).Round(time.Second).String()})
}
func (a *app) action(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var p payload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		fail(w, 400, "Invalid JSON request")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	act := strings.ToLower(strings.TrimSpace(p.Action))
	if act == "put" || act == "get" || act == "peek" || act == "remove" {
		if strings.TrimSpace(p.Key) == "" {
			fail(w, 400, "Key cannot be empty")
			return
		}
	}
	if act == "put" && strings.TrimSpace(p.Value) == "" {
		fail(w, 400, "Value cannot be empty")
		return
	}
	if a.policy == "LFU" {
		switch act {
		case "put":
			ek, _, ev := a.lfu.Put(p.Key, p.Value)
			a.add("PUT", p.Key, "Value stored in LFU cache", "success")
			if ev {
				a.add("EVICT", ek, "Least-frequently-used entry evicted", "warning")
			}
		case "get":
			if v, ok := a.lfu.Get(p.Key); ok {
				a.add("GET", p.Key, "Cache hit: "+v, "success")
			} else {
				a.add("MISS", p.Key, "Key not found", "warning")
			}
		case "remove":
			if _, ok := a.lfu.Remove(p.Key); ok {
				a.add("REMOVE", p.Key, "Entry removed", "info")
			} else {
				a.add("MISS", p.Key, "Key not found", "warning")
			}
		case "resize":
			if p.Capacity < 1 || p.Capacity > 100 {
				fail(w, 400, "Capacity must be between 1 and 100")
				return
			}
			if err := a.lfu.Resize(p.Capacity); err != nil {
				fail(w, 400, err.Error())
				return
			}
			a.capacity = p.Capacity
			a.add("RESIZE", "", "Capacity changed to "+itoa(p.Capacity), "info")
		case "clear":
			a.lfu.Clear()
			a.add("CLEAR", "", "Cache emptied", "info")
		default:
			fail(w, 400, "Unsupported action for LFU policy")
			return
		}
	} else {
		switch act {
		case "put":
			ek, _, ev := a.lru.Put(p.Key, p.Value)
			a.add("PUT", p.Key, "Value stored in LRU cache", "success")
			if ev {
				a.add("EVICT", ek, "Least-recently-used entry evicted", "warning")
			}
		case "get":
			if v, ok := a.lru.Get(p.Key); ok {
				a.add("GET", p.Key, "Cache hit: "+v, "success")
			} else {
				a.add("MISS", p.Key, "Key not found", "warning")
			}
		case "peek":
			if v, ok := a.lru.Peek(p.Key); ok {
				a.add("PEEK", p.Key, "Found without changing recency: "+v, "info")
			} else {
				a.add("MISS", p.Key, "Key not found", "warning")
			}
		case "remove":
			if _, ok := a.lru.Remove(p.Key); ok {
				a.add("REMOVE", p.Key, "Entry removed", "info")
			} else {
				a.add("MISS", p.Key, "Key not found", "warning")
			}
		case "resize":
			if p.Capacity < 1 || p.Capacity > 100 {
				fail(w, 400, "Capacity must be between 1 and 100")
				return
			}
			if err := a.lru.Resize(p.Capacity); err != nil {
				fail(w, 400, err.Error())
				return
			}
			a.capacity = p.Capacity
			a.add("RESIZE", "", "Capacity changed to "+itoa(p.Capacity), "info")
		case "clear":
			a.lru.Clear()
			a.add("CLEAR", "", "Cache emptied", "info")
		default:
			fail(w, 400, "Unknown action")
			return
		}
	}
	jsonOut(w, map[string]bool{"ok": true})
}
func itoa(n int) string {
	const digits = "0123456789"
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(digits[n%10]) + s
		n /= 10
	}
	return s
}
func (a *app) reset(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lru = lru.MustNew[string, string](a.capacity)
	a.lfu, _ = lfu.New[string, string](a.capacity)
	a.history = make([]event, 0)
	a.add("RESET", "", "Workspace reset", "info")
	jsonOut(w, map[string]bool{"ok": true})
}
func (a *app) setPolicy(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var p payload
	if json.NewDecoder(r.Body).Decode(&p) != nil {
		fail(w, 400, "Invalid JSON request")
		return
	}
	policy := strings.ToUpper(strings.TrimSpace(p.Policy))
	if policy != "LRU" && policy != "LFU" {
		fail(w, 400, "Policy must be LRU or LFU")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.policy = policy
	a.lru = lru.MustNew[string, string](a.capacity)
	a.lfu, _ = lfu.New[string, string](a.capacity)
	a.add("POLICY", "", "Switched to "+policy+". Each policy has its own clean workspace.", "info")
	jsonOut(w, map[string]bool{"ok": true})
}
func (a *app) compare(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "GET") {
		return
	}
	sequence := []string{"A", "B", "C", "A", "D", "B", "E", "A", "C", "D", "E", "B", "A", "A", "C", "F", "B", "D"}
	lc := lru.MustNew[string, string](3)
	fc, _ := lfu.New[string, string](3)
	for _, k := range sequence {
		if _, ok := lc.Get(k); !ok {
			lc.Put(k, k)
		}
		if _, ok := fc.Get(k); !ok {
			fc.Put(k, k)
		}
	}
	ls, fs := lc.Stats(), fc.Stats()
	jsonOut(w, map[string]any{"sequence": sequence, "capacity": 3, "results": []map[string]any{{"policy": "LRU", "hits": ls.Hits, "misses": ls.Misses, "evictions": ls.Evictions, "hitRate": percent(ls.Hits, ls.Misses)}, {"policy": "LFU", "hits": fs.Hits, "misses": fs.Misses, "evictions": fs.Evictions, "hitRate": percent(fs.Hits, fs.Misses)}}})
}
func percent(h, m uint64) float64 {
	if h+m == 0 {
		return 0
	}
	return float64(h) / float64(h+m) * 100
}
func (a *app) workload(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, "POST") {
		return
	}
	var p struct {
		Sequence []string `json:"sequence"`
		Capacity int      `json:"capacity"`
	}
	if json.NewDecoder(r.Body).Decode(&p) != nil {
		fail(w, 400, "Invalid workload JSON")
		return
	}
	if len(p.Sequence) == 0 || len(p.Sequence) > 500 {
		fail(w, 400, "Workload must contain between 1 and 500 keys")
		return
	}
	if p.Capacity < 1 || p.Capacity > 100 {
		fail(w, 400, "Capacity must be between 1 and 100")
		return
	}
	lc := lru.MustNew[string, string](p.Capacity)
	fc, _ := lfu.New[string, string](p.Capacity)
	for _, k := range p.Sequence {
		k = strings.TrimSpace(k)
		if k == "" {
			fail(w, 400, "Workload keys cannot be empty")
			return
		}
		if _, ok := lc.Get(k); !ok {
			lc.Put(k, k)
		}
		if _, ok := fc.Get(k); !ok {
			fc.Put(k, k)
		}
	}
	ls, fs := lc.Stats(), fc.Stats()
	jsonOut(w, map[string]any{"operations": len(p.Sequence), "capacity": p.Capacity, "results": []map[string]any{{"policy": "LRU", "hits": ls.Hits, "misses": ls.Misses, "evictions": ls.Evictions, "hitRate": percent(ls.Hits, ls.Misses)}, {"policy": "LFU", "hits": fs.Hits, "misses": fs.Misses, "evictions": fs.Evictions, "hitRate": percent(fs.Hits, fs.Misses)}}})
}
