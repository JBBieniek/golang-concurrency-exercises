package main

// Teaching notes:
// - Implementation lab: Lab 040: Priority queue scheduler skeleton
// - Concepts: priority queue, heap, scheduler.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"container/heap"
	"fmt"
)

type Item struct {
	Name     string
	Priority int
}
type PQ []Item

func (p PQ) Len() int           { return len(p) }
func (p PQ) Less(i, j int) bool { return p[i].Priority > p[j].Priority }
func (p PQ) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p *PQ) Push(x any)        { *p = append(*p, x.(Item)) }
func (p *PQ) Pop() any          { old := *p; x := old[len(old)-1]; *p = old[:len(old)-1]; return x }

func main() {
	pq := &PQ{}
	heap.Push(pq, Item{"low", 1})
	heap.Push(pq, Item{"high", 10})
	heap.Push(pq, Item{"mid", 5})
	for pq.Len() > 0 {
		fmt.Println(heap.Pop(pq))
	}
}
