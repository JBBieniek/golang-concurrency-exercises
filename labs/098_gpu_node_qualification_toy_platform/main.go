package main

// Teaching notes:
// - Implementation lab: Lab 098: GPU node qualification toy platform
// - Concepts: worker pool, validation, fleet simulation.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type Node struct {
	Name string
	GPUs int
}
type Result struct {
	Node    string
	Healthy bool
}

func validate(n Node) Result { return Result{Node: n.Name, Healthy: n.GPUs >= 8} }

func main() {
	nodes := []Node{{"node-a", 8}, {"node-b", 4}, {"node-c", 8}}
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	jobs := make(chan Node)
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	results := make(chan Result)
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
		wg.Add(1)
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() {
			// Defer Done so the WaitGroup is decremented on every return path from this goroutine.
			defer wg.Done()
			// Range over a channel receives values until the channel is closed and drained.
			for n := range jobs {
				results <- validate(n)
			}
		}()
	}
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(jobs)
		// Range over a channel receives values until the channel is closed and drained.
		for _, n := range nodes {
			jobs <- n
		}
	}()
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { wg.Wait(); close(results) }()
	// Range over a channel receives values until the channel is closed and drained.
	for r := range results {
		fmt.Println(r)
	}
}
