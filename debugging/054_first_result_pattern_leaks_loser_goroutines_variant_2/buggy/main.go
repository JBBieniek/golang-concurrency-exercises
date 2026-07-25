package main

// Teaching notes:
// - Debugging lab: 054 first result pattern leaks loser goroutines variant 2 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"time"
)

func main() {
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	out := make(chan int)
	for i := 0; i < 3; i++ {
		i := i
		// Start a goroutine: this code runs concurrently with the caller and needs a clear exit path.
		go func() { time.Sleep(time.Duration(i) * 10 * time.Millisecond); out <- i }()
	}
	fmt.Println("first", <-out)
	time.Sleep(50 * time.Millisecond)
	fmt.Println("BUG: losers may be blocked sending forever")
}
