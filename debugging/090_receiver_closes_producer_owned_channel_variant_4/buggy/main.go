package main

// Teaching notes:
// - Debugging lab: this file is part of the broken/fixed repair track.
// - Purpose: trace goroutine lifetime, channel ownership, close responsibility, locks, cancellation, and shared state.
// - For buggy files, identify the exact deadlock/race/leak/panic rule being violated. For fixed files, compare the corrected lifecycle rule.

import "fmt"

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("BUG: panic recovered:", r)
		}
	}()
	// Unbuffered channel. Ownership rule: the sender/producer should decide when no more sends will happen.
	ch := make(chan int)
	// BUG: this goroutine closes a channel it does not own. The producer below may still send and panic.
	go func() { close(ch) }() // BUG: receiver/non-owner closes producer channel.
	// This send can race with close(ch), producing "send on closed channel" panic.
	ch <- 1
}
