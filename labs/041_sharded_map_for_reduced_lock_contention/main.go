package main

// Teaching notes:
// - Implementation lab: Lab 041: Sharded map for reduced lock contention
// - Concepts: sharding, lock contention, map.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"hash/fnv"
	"sync"
)

type shard struct {
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	mu sync.Mutex
	m  map[string]int
}
type ShardedMap struct{ shards []shard }

func New(n int) *ShardedMap {
	s := &ShardedMap{shards: make([]shard, n)}
	// Range over a channel receives values until the channel is closed and drained.
	for i := range s.shards {
		s.shards[i].m = map[string]int{}
	}
	return s
}
func (s *ShardedMap) shard(k string) *shard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(k))
	return &s.shards[int(h.Sum32())%len(s.shards)]
}
func (s *ShardedMap) Inc(k string) { sh := s.shard(k); sh.mu.Lock(); defer sh.mu.Unlock(); sh.m[k]++ }
func (s *ShardedMap) Get(k string) int {
	sh := s.shard(k)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	return sh.m[k]
}

func main() { sm := New(8); sm.Inc("gpu0"); sm.Inc("gpu0"); fmt.Println(sm.Get("gpu0")) }
