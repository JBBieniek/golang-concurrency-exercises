package main

// Teaching notes:
// - Debugging lab: this file is part of the broken/fixed repair track.
// - Purpose: trace goroutine lifetime, channel ownership, close responsibility, locks, cancellation, and shared state.
// - For buggy files, identify the exact deadlock/race/leak/panic rule being violated. For fixed files, compare the corrected lifecycle rule.

import (
	"fmt"
	"sync"
)

func main() {
	ch := make(chan int)
	var once sync.Once
	safeClose := func() { once.Do(func() { close(ch) }) }
	safeClose()
	safeClose()
	fmt.Println("closed exactly once")
}
