package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lru-cache-library/lfu"
	"lru-cache-library/lru"
)

func main() {
	reader := bufio.NewScanner(os.Stdin)
	cache, _ := lru.New[string, string](3)
	fmt.Println("LRU Cache interactive demo (Go)")
	fmt.Println("Type 'help' to see commands.")
	for {
		fmt.Print("lru> ")
		if !reader.Scan() {
			return
		}
		parts := strings.Fields(reader.Text())
		if len(parts) == 0 {
			continue
		}
		switch strings.ToLower(parts[0]) {
		case "help":
			fmt.Println("put <key> <value> | get <key> | peek <key> | delete <key> | resize <n> | list | stats | clear | compare | exit")
		case "put":
			if len(parts) < 3 {
				fmt.Println("Usage: put <key> <value>")
				continue
			}
			cache.Put(parts[1], strings.Join(parts[2:], " "))
			fmt.Println("Saved.")
		case "get":
			if len(parts) != 2 {
				fmt.Println("Usage: get <key>")
				continue
			}
			v, ok := cache.Get(parts[1])
			if ok {
				fmt.Println("Value:", v)
			} else {
				fmt.Println("Cache miss.")
			}
		case "peek":
			if len(parts) != 2 {
				fmt.Println("Usage: peek <key>")
				continue
			}
			v, ok := cache.Peek(parts[1])
			if ok {
				fmt.Println("Value:", v)
			} else {
				fmt.Println("Not found.")
			}
		case "delete":
			if len(parts) != 2 {
				fmt.Println("Usage: delete <key>")
				continue
			}
			fmt.Println("Removed:", cache.Remove(parts[1]))
		case "resize":
			if len(parts) != 2 {
				fmt.Println("Usage: resize <capacity>")
				continue
			}
			n, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Capacity must be an integer.")
				continue
			}
			if err := cache.Resize(n); err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Capacity updated.")
			}
		case "list":
			for i, e := range cache.Items() {
				fmt.Printf("%d. %s = %s\n", i+1, e.Key, e.Value)
			}
			if cache.Len() == 0 {
				fmt.Println("(empty)")
			}
		case "stats":
			s := cache.Statistics()
			fmt.Printf("Size: %d/%d | Hits: %d | Misses: %d | Evictions: %d | Hit rate: %.2f%%\n", cache.Len(), cache.Capacity(), s.Hits, s.Misses, s.Evictions, s.HitRate)
		case "clear":
			cache.Clear()
			fmt.Println("Cache cleared.")
		case "compare":
			l, _ := lfu.New[string, string](3)
			for _, k := range []string{"A", "B", "C"} {
				l.Put(k, k)
			}
			l.Get("A")
			l.Get("A")
			l.Get("B")
			l.Put("D", "D")
			fmt.Println("LFU example after A,A,B accesses and inserting D:")
			for _, e := range l.Items() {
				fmt.Printf("%s=%s ", e.Key, e.Value)
			}
			fmt.Println()
		case "exit", "quit":
			fmt.Println("Goodbye.")
			return
		default:
			fmt.Println("Unknown command. Type 'help'.")
		}
	}
}
