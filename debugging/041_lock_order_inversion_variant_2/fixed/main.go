package main

// Teaching notes:
// - Debugging lab: 041 lock order inversion variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	var a, b sync.Mutex
	lockBoth := func() { a.Lock(); b.Lock(); b.Unlock(); a.Unlock() }
	lockBoth()
	lockBoth()
	fmt.Println("consistent lock order")
}
