package main

// Teaching notes:
// - Debugging lab: 074 results channel closed too early variant 3 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	results := make(chan int)
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	// Register work before launching the goroutine; Add inside a goroutine can race with Wait.
	wg.Add(1)
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() { defer wg.Done(); results <- 1 }()
	// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
	go func() { wg.Wait(); close(results) }()
	// Range over a channel continues until that channel is closed and drained.
	for v := range results {
		fmt.Println(v)
	}
}
