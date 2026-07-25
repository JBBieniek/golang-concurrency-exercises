package main

// Teaching notes:
// - Implementation lab: Lab 059: Actor-owned state instead of mutex
// - Concepts: actor model, mailbox, state ownership.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

type inc struct{}
type get struct{ reply chan int }

func counterActor(mailbox <-chan any) {
	n := 0
	// Range over a channel receives values until the channel is closed and drained.
	for msg := range mailbox {
		switch m := msg.(type) {
		case inc:
			n++
		case get:
			m.reply <- n
		}
	}
}

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	mb := make(chan any)
	// Start work concurrently in a new goroutine. The caller continues immediately.
	go counterActor(mb)
	mb <- inc{}
	mb <- inc{}
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	reply := make(chan int)
	mb <- get{reply}
	fmt.Println(<-reply)
	// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
	close(mb)
}
