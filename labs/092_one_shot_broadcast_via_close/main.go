package main

// Teaching notes:
// - Implementation lab: Lab 092: One-shot broadcast via close
// - Concepts: goroutine lifecycle, done channel, close as broadcast.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	done := make(chan struct{})
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		fmt.Println("worker: finishing work")
		// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
		close(done)
	}()
	<-done
	fmt.Println("main: observed completion")
}
