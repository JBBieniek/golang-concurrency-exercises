package main

// Teaching notes:
// - Implementation lab: Lab 045: Singleflight-style duplicate suppression
// - Concepts: duplicate suppression, shared result, WaitGroup.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
	"time"
)

type call struct {
	wg  sync.WaitGroup
	val string
	err error
}
type Group struct {
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	mu sync.Mutex
	m  map[string]*call
}

func (g *Group) Do(key string, fn func() (string, error)) (string, error) {
	g.mu.Lock()
	if g.m == nil {
		g.m = map[string]*call{}
	}
	if c := g.m[key]; c != nil {
		g.mu.Unlock()
		// Condition-variable wait: it atomically unlocks, sleeps, then re-locks before returning. Always check the condition in a loop.
		c.wg.Wait()
		return c.val, c.err
	}
	c := &call{}
	c.wg.Add(1)
	g.m[key] = c
	g.mu.Unlock()
	c.val, c.err = fn()
	c.wg.Done()
	g.mu.Lock()
	delete(g.m, key)
	g.mu.Unlock()
	return c.val, c.err
}
func main() {
	var g Group
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() {
			// Defer Done so the WaitGroup is decremented on every return path from this goroutine.
			defer wg.Done()
			v, _ := g.Do("x", func() (string, error) { time.Sleep(50 * time.Millisecond); return "computed", nil })
			fmt.Println(v)
		}()
	}
	// Wait blocks until all registered goroutines have called Done.
	wg.Wait()
}
