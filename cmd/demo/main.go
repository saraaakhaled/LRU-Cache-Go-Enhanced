package main

import (
	"bufio"
	"fmt"
	"lru-cache-library/lru"
	"os"
	"strconv"
	"strings"
)

func main() {
	c := lru.MustNew[string, string](3)
	s := bufio.NewScanner(os.Stdin)
	fmt.Println("LRU Cache Demo — type help for commands")
	for {
		fmt.Print("lru> ")
		if !s.Scan() {
			return
		}
		p := strings.Fields(s.Text())
		if len(p) == 0 {
			continue
		}
		switch strings.ToLower(p[0]) {
		case "help":
			fmt.Println("put KEY VALUE | get KEY | peek KEY | remove KEY | resize N | show | stats | clear | exit")
		case "put":
			if len(p) < 3 {
				fmt.Println("usage: put KEY VALUE")
				continue
			}
			k := p[1]
			v := strings.Join(p[2:], " ")
			ek, ev, ok := c.Put(k, v)
			fmt.Println("stored", k, "=", v)
			if ok {
				fmt.Println("evicted", ek, "=", ev)
			}
		case "get", "peek":
			if len(p) != 2 {
				fmt.Println("usage:", p[0], "KEY")
				continue
			}
			var v string
			var ok bool
			if p[0] == "get" {
				v, ok = c.Get(p[1])
			} else {
				v, ok = c.Peek(p[1])
			}
			if ok {
				fmt.Println("value:", v)
			} else {
				fmt.Println("cache miss")
			}
		case "remove":
			if len(p) != 2 {
				fmt.Println("usage: remove KEY")
				continue
			}
			if v, ok := c.Remove(p[1]); ok {
				fmt.Println("removed:", v)
			} else {
				fmt.Println("not found")
			}
		case "resize":
			if len(p) != 2 {
				fmt.Println("usage: resize N")
				continue
			}
			n, e := strconv.Atoi(p[1])
			if e != nil || c.Resize(n) != nil {
				fmt.Println("capacity must be a positive integer")
			} else {
				fmt.Println("capacity:", n)
			}
		case "show":
			for _, x := range c.Snapshot() {
				fmt.Printf("%s = %s\n", x.Key, x.Value)
			}
		case "stats":
			st := c.Stats()
			fmt.Printf("hits=%d misses=%d evictions=%d hit-rate=%.1f%%\n", st.Hits, st.Misses, st.Evictions, c.HitRate())
		case "clear":
			c.Clear()
			fmt.Println("cache cleared")
		case "exit", "quit":
			return
		default:
			fmt.Println("unknown command; type help")
		}
	}
}
