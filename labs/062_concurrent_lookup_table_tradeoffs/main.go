package main

// Teaching notes:
// - Implementation lab: Lab 062: Concurrent lookup table tradeoffs
// - Concepts: sync.Map, concurrent map, tradeoffs.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func main() {
	// sync.Map is a specialized concurrent map. For most typed state, map+mutex is clearer.
	var m sync.Map
	// sync.Map is a specialized concurrent map. For most typed state, map+mutex is clearer.
	m.Store("node-a", "healthy")
	// sync.Map is a specialized concurrent map. For most typed state, map+mutex is clearer.
	m.Store("node-b", "degraded")
	m.Range(func(k, v any) bool { fmt.Println(k, v); return true })
}
