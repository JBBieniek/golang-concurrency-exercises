package main

// Teaching notes:
// - Implementation lab: Lab 003: Unbuffered channel rendezvous
// - Concepts: unbuffered channel, rendezvous, synchronization.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	ch := make(chan string)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		fmt.Println("goroutine: waiting to send")
		ch <- "hello"
		fmt.Println("goroutine: send completed")
	}()
	fmt.Println("main: received", <-ch)
}
