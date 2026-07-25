# Go Concurrency Concept Guide

This guide explains the concepts that appear across the implementation labs and debugging/fixing labs.

The repo is intentionally interview-oriented. The goal is not to memorize magic recipes. The goal is to learn how to reason about:

- what goroutines exist,
- what they can block on,
- who owns each channel,
- who closes each channel,
- where cancellation flows,
- where shared state exists,
- what synchronization protects that state,
- whether result order matters,
- whether the design can leak goroutines,
- whether errors should fail fast or be collected.

A good Go concurrency answer is usually simple, explicit, and boring in the best possible way.

---

## 1. Concurrency vs parallelism

**Concurrency** means structuring a program as multiple independently progressing tasks. **Parallelism** means actually running tasks at the same time on multiple CPU cores.

Go gives you concurrency with goroutines and channels. Whether work runs in parallel depends on the Go runtime scheduler, available CPUs, blocking behavior, and whether tasks are CPU-bound or I/O-bound.

Interview phrasing:

> Concurrency is about program structure; parallelism is about simultaneous execution. Go makes concurrent structure easy with goroutines, but I still need to reason about scheduling, blocking, and shared state.

---

## 2. Goroutines

A **goroutine** is a lightweight concurrent execution unit managed by the Go runtime. You start one with `go f()`.

```go
package main

import (
    "fmt"
    "sync"
)

func main() {
    var wg sync.WaitGroup
    wg.Add(1)

    go func() {
        defer wg.Done()
        fmt.Println("hello from a goroutine")
    }()

    wg.Wait()
}
```

Important points:

- A goroutine is not exactly an OS thread.
- The Go runtime multiplexes goroutines over OS threads.
- `main` exiting terminates the process, even if other goroutines are still running.
- Use explicit synchronization instead of `time.Sleep` to wait for goroutines.

Common bug:

```go
func main() {
    go fmt.Println("maybe printed")
    // main can exit before the goroutine runs
}
```

Fix: use a channel or `sync.WaitGroup`.

---

## 3. Goroutine lifecycle

Every goroutine should have a clear lifecycle:

1. Who starts it?
2. What does it wait on?
3. What makes it exit?
4. Who observes that it exited?

This matters because goroutines are easy to start and easy to leak.

Good lifecycle pattern:

```go
func worker(done <-chan struct{}, jobs <-chan int) {
    for {
        select {
        case <-done:
            return
        case job, ok := <-jobs:
            if !ok {
                return
            }
            _ = job
        }
    }
}
```

Interview phrasing:

> I try to make goroutine ownership explicit: who launches it, what channel or context stops it, and who waits for it.

---

## 4. Channels

A **channel** is a typed communication mechanism between goroutines.

```go
ch := make(chan int)
go func() { ch <- 42 }()
value := <-ch
```

Channels are useful for:

- passing data between goroutines,
- synchronizing events,
- expressing ownership transfer,
- building pipelines,
- providing backpressure.

Channel directions improve readability:

```go
func producer(out chan<- int) { out <- 1 }
func consumer(in <-chan int) { fmt.Println(<-in) }
```

Use directions in function signatures when possible.

---

## 5. Unbuffered channels and rendezvous

An unbuffered channel has no capacity:

```go
ch := make(chan int)
```

A send blocks until a receiver is ready. A receive blocks until a sender is ready. This means an unbuffered channel is both communication and synchronization.

Example:

```go
done := make(chan struct{})

go func() {
    // do work
    close(done)
}()

<-done
```

This is a one-shot completion signal.

Useful when:

- you want a handoff,
- you want exact synchronization,
- you want the sender and receiver to meet.

Danger:

```go
ch := make(chan int)
ch <- 1 // deadlock if no receiver exists
```

---

## 6. Buffered channels and backpressure

A buffered channel has capacity:

```go
ch := make(chan int, 10)
```

Sends can proceed until the buffer is full. Receives can proceed until the buffer is empty.

Buffered channels are useful for:

- queues,
- smoothing small bursts,
- semaphores,
- worker input queues,
- rate-limiting tokens.

Backpressure happens when the buffer fills and producers block. This is usually good: it prevents unbounded memory growth.

Example:

```go
jobs := make(chan Job, 100)
```

If consumers are slow, producers eventually block instead of allocating forever.

Interview phrasing:

> Buffer size changes performance and blocking behavior, but it should not be used to hide correctness issues.

---

## 7. Channel close semantics

Closing a channel means: no more values will be sent.

```go
close(ch)
```

Receivers can still drain buffered values. After the buffer is empty, receives return the zero value with `ok == false`:

```go
v, ok := <-ch
if !ok {
    // channel closed and drained
}
```

Common consumer pattern:

```go
for v := range ch {
    fmt.Println(v)
}
```

The loop exits when `ch` is closed and drained.

Rules:

- The sender usually closes the channel.
- Receivers usually should not close channels they did not create/own.
- Sending on a closed channel panics.
- Closing a closed channel panics.
- Closing a nil channel panics.
- Receiving from a nil channel blocks forever.

Interview phrasing:

> I treat channel closing as an ownership decision. The goroutine responsible for producing all values is usually responsible for closing the channel.

---

## 8. Done channels

A **done channel** communicates cancellation or completion.

```go
done := make(chan struct{})

go func() {
    // signal everyone waiting
    close(done)
}()

<-done
```

Closing a channel wakes all receivers, so a closed `done` channel can broadcast a one-time event.

Use done channels for small examples. In production code crossing API boundaries, prefer `context.Context`.

---

## 9. One-shot broadcast via close

Closing a channel wakes all goroutines waiting to receive from it.

```go
ready := make(chan struct{})

for i := 0; i < 3; i++ {
    go func(id int) {
        <-ready
        fmt.Println("started", id)
    }(i)
}

close(ready) // all waiters can proceed
```

This is useful for one-time start/stop/ready signals.

Do not use this if you need repeated signals. Use `sync.Cond`, a channel carrying values, or another coordination structure.

---

## 10. `select`

`select` waits on multiple channel operations.

```go
select {
case v := <-values:
    fmt.Println(v)
case <-done:
    return
}
```

Use it for:

- cancellation,
- timeouts,
- multiplexing channels,
- non-blocking send/receive,
- state machines.

If several cases are ready, Go chooses one pseudo-randomly. Do not rely on priority unless you implement it deliberately.

---

## 11. `select` with timeout

Timeout around receive:

```go
select {
case v := <-ch:
    fmt.Println(v)
case <-time.After(100 * time.Millisecond):
    fmt.Println("timeout")
}
```

For repeated loops, prefer `time.NewTimer` or `time.NewTicker` when appropriate so you avoid creating many timers unnecessarily.

---

## 12. Non-blocking `select` with `default`

A `default` case makes `select` non-blocking.

```go
select {
case v := <-ch:
    fmt.Println("got", v)
default:
    fmt.Println("nothing ready")
}
```

Use carefully. A loop with `default` can become a CPU-burning busy loop:

```go
for {
    select {
    case v := <-ch:
        _ = v
    default:
        // spins extremely fast
    }
}
```

Fix by blocking, sleeping, using a ticker, or redesigning.

---

## 13. Try-send / try-receive

Non-blocking send:

```go
select {
case ch <- value:
    fmt.Println("sent")
default:
    fmt.Println("not sent")
}
```

Non-blocking receive:

```go
select {
case v := <-ch:
    fmt.Println("received", v)
default:
    fmt.Println("no value available")
}
```

Useful for best-effort logging, metrics, or dropping optional work. Dangerous if required work can silently disappear.

---

## 14. Nil channels

A nil channel blocks forever on send and receive.

```go
var ch chan int
<-ch // blocks forever
```

This sounds useless, but it is powerful in `select`: set a channel variable to nil to disable that case.

```go
for ch1 != nil || ch2 != nil {
    select {
    case v, ok := <-ch1:
        if !ok { ch1 = nil; continue }
        _ = v
    case v, ok := <-ch2:
        if !ok { ch2 = nil; continue }
        _ = v
    }
}
```

This avoids repeatedly selecting a closed channel.

---

## 15. Timers and tickers

`time.Timer` fires once. `time.Ticker` fires repeatedly.

```go
ticker := time.NewTicker(time.Second)
defer ticker.Stop()

for {
    select {
    case <-ticker.C:
        fmt.Println("heartbeat")
    case <-done:
        return
    }
}
```

Always stop tickers you create when you no longer need them.

Common uses:

- periodic heartbeat,
- rate limiting,
- batch flush by timeout,
- monitoring loop.

---

## 16. Heartbeats

A heartbeat is a periodic signal that a worker/service is alive.

```go
func heartbeat(ctx context.Context, every time.Duration) {
    ticker := time.NewTicker(every)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            fmt.Println("alive")
        }
    }
}
```

In real systems, heartbeat messages usually include timestamps, IDs, health status, or metrics.

---

## 17. `sync.WaitGroup`

A `WaitGroup` waits for a group of goroutines to finish.

```go
var wg sync.WaitGroup

for i := 0; i < 3; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        // work
    }()
}

wg.Wait()
```

Rules:

- Call `Add` before starting the goroutine.
- Use `defer wg.Done()` near the top of the goroutine.
- A `WaitGroup` does not collect results or errors. Use channels or shared state for that.
- Do not copy a `WaitGroup` after use.

Common bug:

```go
go func() {
    wg.Add(1) // wrong: Wait may happen before Add
    defer wg.Done()
}()
wg.Wait()
```

---

## 18. Worker pools

A worker pool limits concurrency by running a fixed number of workers consuming jobs from a channel.

```go
jobs := make(chan int)
results := make(chan int)
var wg sync.WaitGroup

for i := 0; i < 4; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        for job := range jobs {
            results <- job * job
        }
    }()
}

go func() {
    defer close(jobs)
    for _, job := range []int{1, 2, 3, 4} {
        jobs <- job
    }
}()

go func() {
    wg.Wait()
    close(results)
}()

for r := range results {
    fmt.Println(r)
}
```

Key idea: fixed worker count gives bounded concurrency and predictable resource usage.

---

## 19. Ordered worker pool results

Concurrent work often finishes out of order. If output order must match input order, carry the input index.

```go
type Job struct { Index, Value int }
type Result struct { Index, Value int }

out := make([]int, len(input))
for result := range results {
    out[result.Index] = result.Value
}
```

Interview question to ask:

> Should results be returned in completion order, or should they preserve input order?

That question shows maturity.

---

## 20. Bounded concurrency with a semaphore channel

A buffered channel can act as a semaphore.

```go
sem := make(chan struct{}, 8)

sem <- struct{}{}        // acquire
defer func() { <-sem }() // release
```

Full example:

```go
var wg sync.WaitGroup
sem := make(chan struct{}, 4)

for _, item := range items {
    item := item
    sem <- struct{}{}
    wg.Add(1)
    go func() {
        defer wg.Done()
        defer func() { <-sem }()
        process(item)
    }()
}

wg.Wait()
```

Be careful: if a goroutine panics or returns early before releasing the token, the system can deadlock. Use `defer` after acquiring.

---

## 21. Custom semaphore type

A custom semaphore wraps the channel pattern.

```go
type Semaphore struct{ ch chan struct{} }

func NewSemaphore(n int) *Semaphore {
    return &Semaphore{ch: make(chan struct{}, n)}
}

func (s *Semaphore) Acquire() { s.ch <- struct{}{} }
func (s *Semaphore) Release() { <-s.ch }
```

Cancelable acquire:

```go
func (s *Semaphore) AcquireContext(ctx context.Context) error {
    select {
    case s.ch <- struct{}{}:
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}
```

---

## 22. Rate limiting

Rate limiting controls how often work starts.

Simple steady limiter:

```go
ticker := time.NewTicker(100 * time.Millisecond)
defer ticker.Stop()

for _, req := range requests {
    <-ticker.C
    handle(req)
}
```

This allows roughly one request every 100ms.

---

## 23. Token bucket rate limiter

A token bucket allows bursts up to capacity while maintaining an average rate.

Concept:

- A bucket holds N tokens.
- A ticker periodically adds tokens, up to capacity.
- Each operation consumes one token.
- If no token is available, the operation waits or is rejected.

Sketch:

```go
tokens := make(chan struct{}, capacity)

// fill initially for burst
for i := 0; i < capacity; i++ { tokens <- struct{}{} }

ticker := time.NewTicker(interval)
go func() {
    for range ticker.C {
        select {
        case tokens <- struct{}{}:
        default: // bucket full
        }
    }
}()

<-tokens // acquire permission
```

---

## 24. Fan-out

Fan-out means multiple workers read from the same input channel.

```go
for i := 0; i < workers; i++ {
    go worker(input)
}
```

The workers divide the work. Each value from the input channel is received by one worker.

Useful for parallelizing independent tasks.

---

## 25. Fan-in / merge

Fan-in means merging several channels into one output channel.

```go
func merge[T any](chs ...<-chan T) <-chan T {
    out := make(chan T)
    var wg sync.WaitGroup

    for _, ch := range chs {
        ch := ch
        wg.Add(1)
        go func() {
            defer wg.Done()
            for v := range ch {
                out <- v
            }
        }()
    }

    go func() {
        wg.Wait()
        close(out)
    }()

    return out
}
```

Key rule: close the merged output only after all input-forwarding goroutines finish.

---

## 26. Pipelines

A pipeline is a chain of stages. Each stage receives from one channel and sends to another.

```go
func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for v := range in {
            out <- v * v
        }
    }()
    return out
}
```

Good pipeline stages:

- close their output when done,
- drain or respect cancellation,
- avoid leaking when downstream stops early.

---

## 27. Pipeline cancellation

If a downstream stage stops early, upstream goroutines can block forever sending values. Use `context` or `done`.

```go
func stage(ctx context.Context, in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for {
            select {
            case <-ctx.Done():
                return
            case v, ok := <-in:
                if !ok { return }
                select {
                case out <- v * 2:
                case <-ctx.Done():
                    return
                }
            }
        }
    }()
    return out
}
```

Notice there is cancellation around both receive and send.

---

## 28. Tee

A tee duplicates one input stream into two output streams.

Concept:

```text
input -> tee -> out1
             -> out2
```

Challenge: both outputs must receive each value, and if one output is slow, the tee can block. A robust tee uses `select` and nil-channel disabling to avoid sending the same value twice to one output.

Use cases:

- send results to a consumer and a logger,
- split metrics to storage and live dashboard.

---

## 29. Or-done wrapper

An or-done wrapper lets a consumer stop reading when cancellation happens.

```go
func orDone[T any](done <-chan struct{}, in <-chan T) <-chan T {
    out := make(chan T)
    go func() {
        defer close(out)
        for {
            select {
            case <-done:
                return
            case v, ok := <-in:
                if !ok { return }
                select {
                case out <- v:
                case <-done:
                    return
                }
            }
        }
    }()
    return out
}
```

This avoids goroutine leaks when downstream cancels.

---

## 30. `context.Context`

`context.Context` carries cancellation, deadlines, and request-scoped values.

Most concurrency interviews care about cancellation/deadlines, not values.

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

select {
case <-ctx.Done():
    return ctx.Err()
case v := <-ch:
    _ = v
}
```

Rules:

- Pass `ctx` as the first parameter in functions that may block or do I/O.
- Call `cancel()` to release resources.
- Workers should observe `ctx.Done()`.
- Do not store contexts in structs unless there is a strong reason.

---

## 31. Context timeout budget

Use `WithTimeout` to bound an operation.

```go
ctx, cancel := context.WithTimeout(parent, 500*time.Millisecond)
defer cancel()

err := call(ctx)
```

For nested work, decide whether each operation gets its own timeout or shares a total request budget.

Interview phrasing:

> I distinguish per-operation timeout from whole-request deadline. A child timeout should not accidentally exceed the parent context's deadline.

---

## 32. Fail-fast worker pool

Fail-fast means the first error cancels remaining work.

Pattern:

- create a child context,
- workers check the context,
- first error stores/sends error and calls cancel,
- job producer stops sending when context is canceled,
- results channel closes after workers exit.

Key idea: cancellation is cooperative.

---

## 33. First-success-wins

Run several attempts concurrently. Use the first successful result, cancel the rest.

```go
ctx, cancel := context.WithCancel(parent)
defer cancel()

results := make(chan Result, len(backends))
for _, b := range backends {
    b := b
    go func() {
        v, err := b.Call(ctx)
        results <- Result{v, err}
    }()
}

for range backends {
    r := <-results
    if r.Err == nil {
        cancel()
        return r.Value, nil
    }
}
```

Danger: if `results` is unbuffered and you return early, loser goroutines may block trying to send. Use a buffer, cancellation-aware send, or drain.

---

## 34. Batching by size or timeout

Batching reduces overhead by grouping items.

Flush when:

- batch reaches N items,
- timer expires,
- input closes,
- context is canceled.

Sketch:

```go
batch := make([]Event, 0, max)
timer := time.NewTimer(timeout)

flush := func() {
    if len(batch) > 0 {
        send(batch)
        batch = make([]Event, 0, max)
    }
}
```

Important timer rule: if reusing timers, stop/drain/reset carefully.

---

## 35. Coalescing small writes

Coalescing is batching for output operations. Example: an async logger collects many small log messages and writes them in fewer larger writes.

Tradeoff:

- better throughput,
- slightly higher latency,
- requires flush on shutdown.

Interview angle:

> I would make the shutdown path flush pending work, otherwise messages can be lost.

---

## 36. Single-goroutine ownership / aggregator

Instead of locking shared state, give one goroutine ownership of that state and communicate through channels.

```go
type Msg struct { Key string; Delta int }
updates := make(chan Msg)

// owner goroutine
counts := map[string]int{}
go func() {
    for u := range updates {
        counts[u.Key] += u.Delta
    }
}()
```

This is the actor-ish pattern. It avoids data races by avoiding shared mutable state.

Tradeoff: one owner goroutine can become a bottleneck.

---

## 37. Actor/mailbox pattern

An actor owns state and receives messages through a mailbox channel.

```go
type request struct {
    delta int
    reply chan int
}

mailbox := make(chan request)

go func() {
    count := 0
    for req := range mailbox {
        count += req.delta
        req.reply <- count
    }
}()
```

Useful when operations must be serialized and state invariants matter.

---

## 38. `sync.Mutex`

A mutex protects shared mutable state.

```go
type Counter struct {
    mu sync.Mutex
    n int
}

func (c *Counter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.n++
}
```

Rules:

- Keep critical sections small.
- Do not copy a struct containing a mutex after use.
- Do not call unknown/external code while holding a lock unless you understand the risk.
- Use `defer Unlock` for safety, but in tight loops sometimes unlock explicitly.

---

## 39. `sync.RWMutex`

`RWMutex` allows multiple readers or one writer.

```go
mu.RLock()
v := cache[key]
mu.RUnlock()

mu.Lock()
cache[key] = value
mu.Unlock()
```

Useful for read-heavy workloads. Not automatically faster than `Mutex`; overhead and contention patterns matter.

Pitfall: do not try to upgrade `RLock` to `Lock` while holding the read lock. That can deadlock.

---

## 40. Lock order inversion

If goroutine A locks `mu1` then `mu2`, while goroutine B locks `mu2` then `mu1`, they can deadlock.

Fix:

- define a global lock order,
- reduce number of locks,
- use a single higher-level lock,
- use channel ownership instead.

---

## 41. Shared maps

Go maps are not safe for concurrent read/write without synchronization.

Use:

- `map + Mutex`,
- `map + RWMutex`,
- sharded map,
- `sync.Map` for specialized cases.

Plain map + lock is usually best when you need type safety and invariants.

---

## 42. Sharded maps / sharded counters

Sharding reduces lock contention by splitting state across multiple locks.

```go
type shard struct {
    mu sync.Mutex
    m map[string]int
}

type ShardedMap struct {
    shards []shard
}
```

Choose shard by hashing the key. This allows independent keys to be updated concurrently.

Tradeoff: more complexity, harder full-map operations.

---

## 43. Concurrent histograms

A concurrent histogram counts events into buckets.

Options:

- one global lock,
- sharded locks,
- atomics per bucket,
- channel-owned aggregator.

Choice depends on update frequency, read frequency, and number of buckets.

---

## 44. `sync/atomic`

Atomics provide low-level operations like atomic load/store/add/CAS.

```go
var n atomic.Int64
n.Add(1)
fmt.Println(n.Load())
```

Use atomics for simple counters, flags, and low-level structures. Avoid mixing atomic and non-atomic access to the same variable.

Interview phrasing:

> I prefer locks or channels unless the state is very small and the atomic usage stays obvious.

---

## 45. Compare-and-swap (CAS)

CAS means: set a value only if it still equals an expected old value.

Concept:

```go
for {
    old := ptr.Load()
    new := compute(old)
    if ptr.CompareAndSwap(old, new) {
        break
    }
}
```

Used in lock-free structures. Under contention, CAS can spin and retry many times.

Danger: lock-free is not automatically faster or simpler.

---

## 46. Lock-free stack: Treiber stack

A Treiber stack is a classic lock-free stack using an atomic pointer to the head.

Push:

1. read old head,
2. set new node's next to old head,
3. CAS head from old to new,
4. retry if CAS fails.

Pop:

1. read old head,
2. if nil, empty,
3. read next,
4. CAS head from old to next,
5. retry if CAS fails.

Educational value: great for learning CAS loops. Production value: be careful; memory reclamation and ABA-like issues are serious in many low-level environments.

---

## 47. Lock-free Michael-Scott queue

A Michael-Scott queue is a classic linked lock-free queue using atomic head and tail pointers.

Concept:

- enqueue links a node at the tail,
- dequeue advances the head,
- CAS handles contention,
- tail may lag and need helping.

In Go, garbage collection reduces some memory reclamation pain, but lock-free structures still need careful reasoning and benchmarking.

Interview phrasing:

> I can explain the lock-free idea, but in production Go I would usually choose channels or a locked queue unless profiling proved the need.

---

## 48. `sync.Map`

`sync.Map` is a concurrent map optimized for certain patterns, such as keys written once and read many times, or disjoint key ownership.

```go
var m sync.Map
m.Store("key", 123)
v, ok := m.Load("key")
```

Do not use it as the default map. A plain map with a lock is often clearer and type-safe.

---

## 49. `sync.Once`

`sync.Once` runs initialization exactly once.

```go
var once sync.Once
var cfg Config

func GetConfig() Config {
    once.Do(func() { cfg = loadConfig() })
    return cfg
}
```

Important: if the function panics, `Once` still considers it done. That behavior is a common debugging lab.

---

## 50. `sync.Cond`

A condition variable lets goroutines wait until a predicate over shared state becomes true.

```go
mu := sync.Mutex{}
cond := sync.NewCond(&mu)

cond.L.Lock()
for !ready {
    cond.Wait()
}
cond.L.Unlock()
```

Always wait in a loop because:

- another goroutine may consume the condition first,
- wakeups do not mean the predicate is definitely true,
- the loop documents the real condition.

Use `Signal` to wake one waiter, `Broadcast` to wake all.

---

## 51. Blocking queue with `sync.Cond`

A blocking queue wraps a slice with a mutex and condition variable.

`Push`:

- lock,
- append item,
- signal waiter,
- unlock.

`Pop`:

- lock,
- while empty wait,
- remove item,
- unlock.

This is how you build a condition-based queue when channels are not the right fit.

Channels are usually simpler, but a blocking queue can expose methods like `Len`, `Close`, or priority behavior.

---

## 52. `sync.Pool`

`sync.Pool` stores temporary reusable objects to reduce allocation pressure.

```go
var pool = sync.Pool{
    New: func() any { return make([]byte, 0, 4096) },
}

buf := pool.Get().([]byte)
buf = buf[:0]
// use buf
pool.Put(buf)
```

Important:

- Items may disappear at any time.
- Do not use it for required ownership/lifecycle.
- Great for temporary buffers in high-throughput paths.

---

## 53. Future / Promise / Async result

Go does not have built-in futures/promises. You can model them with a channel.

```go
type Result[T any] struct {
    Value T
    Err error
}

type Future[T any] struct {
    ch chan Result[T]
}

func Async[T any](fn func() (T, error)) Future[T] {
    ch := make(chan Result[T], 1)
    go func() {
        v, err := fn()
        ch <- Result[T]{v, err}
    }()
    return Future[T]{ch: ch}
}

func (f Future[T]) Await() (T, error) {
    r := <-f.ch
    return r.Value, r.Err
}
```

Use a buffered channel of size 1 so the producer can complete even if nobody awaits immediately.

---

## 54. Cancelable promise

A cancelable future uses context.

```go
func AwaitContext[T any](ctx context.Context, f Future[T]) (T, error) {
    select {
    case r := <-f.ch:
        return r.Value, r.Err
    case <-ctx.Done():
        var zero T
        return zero, ctx.Err()
    }
}
```

This cancels the wait. The underlying work only stops if the worker itself observes the context.

---

## 55. Countdown latch

A countdown latch waits until N events happen.

Go equivalent is often `sync.WaitGroup`.

Custom concept:

- initialize with count N,
- `Done` decrements,
- waiters unblock at zero.

Useful conceptually for “wait until N services are ready”.

---

## 56. Cyclic barrier / phase barrier

A barrier blocks participants until all have arrived. A cyclic barrier can be reused across phases.

Use cases:

- repeated simulation rounds,
- benchmark phases,
- test harness stages.

Implementation usually needs:

- mutex,
- condition variable,
- count of arrived goroutines,
- generation number to separate phases.

Without a generation number, goroutines from different rounds can interfere.

---

## 57. Pub/sub bus

Publish-subscribe broadcasts messages to subscribers.

Design choices:

- Does publisher block on slow subscribers?
- Are subscriber channels buffered?
- Are messages dropped when subscribers are slow?
- How does unsubscribe work?
- Who closes subscriber channels?

Simple design:

```go
type Bus struct {
    mu sync.Mutex
    subs map[chan Event]struct{}
}
```

Broadcast while holding lock can block everyone if one subscriber is slow. Often you copy subscribers under lock, then send outside the lock, or use non-blocking sends with drop policy.

---

## 58. Priority queue scheduler

A priority queue executes high-priority tasks first.

Go has `container/heap`, but no built-in generic priority queue type.

Scheduler concerns:

- priority ordering,
- fairness/starvation,
- blocking when no tasks exist,
- shutdown,
- cancellation.

Priority scheduling plus concurrency is harder than FIFO because workers may need to wait for the scheduler to choose next task.

---

## 59. Dependency scheduler and topological order

A dependency scheduler runs tasks when their prerequisites are done.

Common model:

- graph of dependencies,
- indegree count for each task,
- ready queue for tasks with indegree zero,
- when a task finishes, decrement dependents,
- enqueue newly ready tasks.

Concurrency concerns:

- protect graph state,
- handle failure propagation,
- avoid launching dependents after canceled prerequisites.

---

## 60. Errgroup-like task group

`errgroup` is a common Go pattern: run multiple goroutines, wait for them, return first error, often cancel the rest.

Core pieces:

- `sync.WaitGroup`,
- first error storage under lock or `sync.Once`,
- child context with cancel,
- `Wait()`.

Interview phrasing:

> `WaitGroup` handles lifecycle; errgroup-like code adds error propagation and cancellation.

---

## 61. Singleflight / duplicate suppression

Singleflight prevents duplicate concurrent work for the same key.

Example: 100 goroutines request the same expensive config. Only one actually computes it; the rest wait for that result.

Core idea:

- map key -> in-flight call,
- first caller starts work,
- followers wait,
- when work finishes, result is shared and key is removed.

Useful for cache stampede prevention.

---

## 62. Cache stampede prevention

A cache stampede happens when many requests miss the cache at once and all recompute the same value.

Fixes:

- singleflight,
- early refresh,
- jittered TTLs,
- stale-while-revalidate,
- request coalescing.

In this lab repo, singleflight is the key concurrency pattern.

---

## 63. Async logger

An async logger decouples producers from slow output.

Common design:

- producers send messages to a buffered channel,
- logger goroutine writes them,
- close/shutdown flushes remaining messages.

Tradeoffs:

- Blocking producers preserves logs but can slow app.
- Non-blocking producers avoid slowdown but may drop logs.
- Shutdown must flush.

---

## 64. Non-blocking-ish logger mailbox

“Non-blocking-ish” often means best-effort send:

```go
select {
case logs <- msg:
default:
    // drop or count dropped log
}
```

Always define the drop policy. Silent dropping is dangerous unless intentional.

---

## 65. Metrics collector goroutine

A metrics collector often owns aggregation state and receives updates via channel.

Benefits:

- no locks for update path except channel synchronization,
- one place to aggregate,
- easy periodic flush.

Risks:

- collector can become bottleneck,
- channel buffer can fill,
- shutdown must flush pending metrics.

---

## 66. Atomic metrics counter

For simple metrics counters, atomics are often appropriate.

```go
var requests atomic.Int64
requests.Add(1)
```

Use for independent counters. If you need multi-field invariants, use a mutex or single owner goroutine.

---

## 67. Health event aggregation

Health aggregation means grouping system events by key: node, GPU, service, error type, etc.

Patterns:

- actor-owned map,
- sharded map,
- mutex-protected map,
- periodic flush.

Interview angle for infrastructure roles:

> Raw events are useful only when turned into actionable state: counters, rates, failure streaks, last-seen timestamps, and alerts.

---

## 68. Fleet validation worker pool

A fleet validation worker pool runs checks across many nodes.

Core pieces:

- job queue of node/check pairs,
- bounded workers,
- per-check timeout,
- cancellation on severe failure,
- result aggregation,
- ordered or keyed output.

This is directly relevant to infrastructure validation interviews.

---

## 69. Node qualification toy platform

A node qualification platform runs a suite of checks before accepting a node.

Design questions:

- Which checks can run in parallel?
- Which checks depend on others?
- How are timeouts enforced?
- Are failures fail-fast or collected?
- What metrics/logs are emitted?
- How is the result represented?

This maps concurrency patterns to real platform thinking.

---

## 70. Benchmark job worker pool

Benchmark jobs often require controlled concurrency because too many concurrent benchmarks can distort measurements.

Important:

- bound concurrency,
- isolate resources,
- record timing,
- avoid benchmark harness overhead dominating,
- collect errors and results clearly.

---

## 71. Handshake synchronization

A handshake is a two-way synchronization.

Example:

```go
ready := make(chan struct{})
ack := make(chan struct{})

go func() {
    close(ready)
    <-ack
}()

<-ready
close(ack)
```

Use when one goroutine must wait until another has reached a specific point.

---

## 72. Backpressure experiment

Backpressure is visible when producers block because consumers are slow.

Things to tweak:

- channel buffer size,
- producer rate,
- consumer delay,
- worker count.

What to observe:

- throughput,
- latency,
- memory growth,
- blocking behavior.

---

## 73. Broadcast status updates

Broadcasting to many receivers is tricky because slow receivers can block the broadcaster.

Policies:

- block until all receive,
- buffered subscribers,
- drop when subscriber is slow,
- disconnect slow subscriber,
- per-subscriber goroutine.

No universal answer. The right policy depends on whether every update is required.

---

## 74. Shared slice append race

Appending to a shared slice from multiple goroutines is unsafe without synchronization.

Bad:

```go
results = append(results, value) // from many goroutines
```

Fixes:

- mutex around append,
- result channel to single collector,
- preallocate by index if each goroutine owns a unique slot.

Best for ordered results:

```go
out[i] = value // safe if each i is unique and all goroutines finish before reading
```

Still ensure no concurrent read while writes are in progress.

---

## 75. Race detector

Use:

```bash
go test -race ./...
go run -race ./path/to/package
```

It finds data races that occur during that execution. It cannot prove absence of races in code paths not exercised.

Use the race detector heavily during prep.

---

## 76. Goroutine leaks

A goroutine leak happens when a goroutine remains blocked forever after it is no longer useful.

Common causes:

- blocked send after receiver returned,
- worker waiting forever on never-closed jobs channel,
- missing context cancellation,
- first-result pattern that abandons losers,
- pipeline downstream stops early.

Debug thinking:

> What is each goroutine blocked on, and what event can unblock it?

---

## 77. Deadlocks

A deadlock happens when goroutines wait forever for events that cannot happen.

Common Go deadlocks:

- send with no receiver,
- receive with no sender,
- range over channel never closed,
- lock order inversion,
- `WaitGroup` count never reaches zero,
- semaphore token leak.

Go may detect when all goroutines are asleep and panic with a deadlock message.

---

## 78. Send on closed channel

Sending on a closed channel panics.

Bad designs often have multiple senders and no clear closer.

Fixes:

- only producer owner closes,
- use `WaitGroup` to close after all senders exit,
- use a separate done/context channel for cancellation,
- do not close a channel just to tell senders to stop unless ownership is clear.

---

## 79. Results channel closing

In worker pools, workers send results. The results channel should close only after all workers are done.

Pattern:

```go
go func() {
    wg.Wait()
    close(results)
}()
```

Closing too early causes panic when a worker sends. Never closing causes receiver to range forever.

---

## 80. Blocking send after cancellation

If a worker sends to a results channel after the caller canceled and stopped receiving, it may block forever.

Fix:

```go
select {
case results <- r:
case <-ctx.Done():
    return
}
```

Use cancellation-aware sends in long-lived systems and pipelines.

---

## 81. `len(ch)` correctness trap

`len(ch)` tells how many values are currently buffered. In concurrent code, that fact can become stale immediately.

Do not write correctness logic like:

```go
if len(ch) > 0 {
    v := <-ch // not guaranteed safe in general with other receivers
}
```

Use `select` for non-blocking receive.

---

## 82. Busy loop from `select default`

A loop with `default` can spin:

```go
for {
    select {
    case <-done:
        return
    default:
    }
}
```

Fix by blocking on something meaningful, using a ticker, sleeping, or restructuring.

---

## 83. Panic path skips cleanup

If a goroutine panics before `wg.Done()` or semaphore release, other goroutines may hang.

Use `defer` for cleanup:

```go
wg.Add(1)
go func() {
    defer wg.Done()
    defer release()
    work()
}()
```

If you recover from panic, do it deliberately and report the error.

---

## 84. Semaphore token leak

If you acquire a semaphore and return without release, future acquirers can block forever.

```go
sem <- struct{}{}
defer func(){ <-sem }()
```

Put the defer immediately after acquire.

---

## 85. `sync.Once` panic behavior

If the function passed to `once.Do` panics, Go still treats the `Once` as done. Later calls will not retry.

This surprises people implementing lazy initialization.

If you need retry-on-failure, implement a different pattern with a mutex and explicit state.

---

## 86. `sync.Cond` wait without loop

Bad:

```go
cond.Wait()
// assume condition true
```

Good:

```go
for !condition() {
    cond.Wait()
}
```

The condition is the truth; the signal is only a hint to re-check.

---

## 87. Copying mutexes

Do not copy a value containing a mutex after use.

Bad:

```go
type Counter struct {
    mu sync.Mutex
    n int
}

func (c Counter) Inc() { // value receiver copies mutex
    c.mu.Lock()
    defer c.mu.Unlock()
    c.n++
}
```

Use pointer receiver:

```go
func (c *Counter) Inc() { ... }
```

---

## 88. Defer unlock inside loop

This can accidentally hold all locks until function return:

```go
for _, item := range items {
    mu.Lock()
    defer mu.Unlock() // bad in loop if loop continues long
    process(item)
}
```

Fix:

```go
for _, item := range items {
    mu.Lock()
    process(item)
    mu.Unlock()
}
```

Or move loop body into a helper function if you want defer.

---

## 89. RWMutex upgrade deadlock

This is dangerous:

```go
mu.RLock()
if needWrite {
    mu.Lock() // deadlock risk: still holding read lock
}
```

Fix by releasing `RLock`, then acquiring `Lock`, then re-checking condition because state may have changed.

---

## 90. Lock around shared resource usage

Some resources cannot be used concurrently even if the language allows it.

Examples:

- non-thread-safe client,
- file writer with ordering requirements,
- shared test fixture,
- hardware device handle.

A mutex can serialize access.

---

## 91. Graceful shutdown

Graceful shutdown means:

- stop accepting new work,
- let in-flight work finish or cancel it,
- flush logs/metrics/batches,
- close channels exactly once,
- wait for goroutines.

Pattern:

```go
cancel()
close(input)
wg.Wait()
flush()
```

Exact order depends on ownership.

---

## 92. API call concurrency

Concurrent API calls usually need:

- bounded concurrency,
- timeout per call,
- retry policy,
- result ordering if caller expects it,
- fail-fast or collect-all decision,
- rate limiting.

Good interview question:

> Should partial success be returned, or should one failed call fail the whole operation?

---

## 93. Per-operation timeout vs global deadline

A global context deadline bounds the whole operation. A per-operation timeout bounds each sub-operation.

Example:

```go
parent, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

for _, item := range items {
    child, cancelChild := context.WithTimeout(parent, 500*time.Millisecond)
    err := doOne(child, item)
    cancelChild()
    _ = err
}
```

Be careful not to defer many child cancels in a long loop; call them when each iteration completes.

---

## 94. CPU-style transformation pipeline

A CPU-style transformation pipeline applies stages like parse -> transform -> aggregate.

For CPU-bound work:

- bound worker count near CPU count or resource constraints,
- avoid too much channel overhead for tiny operations,
- measure.

Concurrency is not automatically faster.

---

## 95. Benchmarking concurrent code

Concurrent benchmarks are easy to distort.

Watch for:

- measuring startup instead of steady state,
- too much logging,
- scheduler noise,
- data races,
- unbounded goroutines,
- benchmark itself becoming bottleneck.

Use `go test -bench` for serious benchmarking. In these labs, examples are educational.

---

## 96. `sync.Pool` reusable scratch buffers

Use scratch buffers to avoid repeated allocation in hot paths.

But always reset before reuse:

```go
buf := pool.Get().([]byte)
buf = buf[:0]
defer pool.Put(buf)
```

Never assume a later `Get` returns the same object.

---

## 97. Concurrent config cache

Config caches usually need:

- safe reads,
- occasional writes/refresh,
- consistent snapshots,
- maybe singleflight to avoid many refreshes.

Options:

- `RWMutex`,
- `atomic.Value` for whole immutable config snapshots,
- `sync.Map` for independent keys.

---

## 98. Lookup table tradeoffs

Concurrent lookup table options:

- immutable map swapped atomically,
- `RWMutex` protected map,
- `sync.Map`,
- sharded map.

Choose based on read/write ratio and whether updates need to preserve invariants across multiple keys.

---

## 99. Broadcast vs queue

A queue gives each message to one consumer. A broadcast gives each message to all subscribers.

Channels naturally model queues. Broadcast requires extra structure: multiple subscriber channels, closing a channel, or `sync.Cond`.

---

## 100. Structured task group

Structured concurrency means child work is tied to a parent scope. When the parent returns, children should be done or canceled.

In Go, this is usually built from:

- `context`,
- `WaitGroup`,
- error channel or errgroup-like type.

Goal: avoid orphan goroutines.

---

# Debugging checklist

For any broken concurrent Go code, ask:

1. What goroutines exist?
2. What is each goroutine blocked on?
3. Who closes each channel?
4. Can a send happen after close?
5. Can a receive wait forever?
6. Is every `WaitGroup.Add` paired with `Done`?
7. Is `Add` called before launching the goroutine?
8. Is shared state protected?
9. Is a map accessed concurrently?
10. Is cancellation observed during blocking sends and receives?
11. Are semaphore tokens always released?
12. Does an early return skip cleanup?
13. Could a downstream consumer stop early and leak upstream?
14. Is `select default` causing a busy loop?
15. Are results required to be ordered?

---

# Interview answer templates

## Mutex vs channel

> I use a mutex when the main problem is protecting shared state and its invariants. I use channels when the main problem is communication, work distribution, ownership transfer, or cancellation. In Go both are normal; I choose the simpler one for the design.

## How to avoid goroutine leaks

> I make every goroutine's exit condition explicit, usually through channel close or context cancellation. I also make sends cancellation-aware if the receiver may stop early.

## How to design a worker pool

> I use a jobs channel, fixed number of workers, a result channel, and a WaitGroup. The job producer closes jobs. A separate goroutine waits for workers and closes results.

## How to handle first error

> I create a child context with cancel. The first worker seeing an error records/sends it and calls cancel. The producer and workers both select on context cancellation so the system shuts down cooperatively.

## How to preserve order

> I attach the input index to each job and write each result into a preallocated output slice at that index.

## How to debug a deadlock

> I identify every goroutine and what it is blocked on: send, receive, lock, WaitGroup, or condition variable. Then I check whether the corresponding unblock event can still happen.

---

# What to tweak in labs

Across the labs, try changing:

- worker count: 1, 2, 4, 64,
- channel buffer size: 0, 1, 10, 1000,
- producer speed vs consumer speed,
- timeout duration,
- context cancellation point,
- whether results are ordered,
- whether first error cancels or all errors are collected,
- whether sends are cancellation-aware,
- whether logs/metrics are blocking or best-effort,
- lock granularity,
- map sharding count,
- atomic vs mutex counters,
- subscriber buffer size,
- ticker interval,
- batch size and flush timeout.

When tweaking, ask:

- Did throughput change?
- Did latency change?
- Did goroutines exit?
- Did memory usage grow?
- Did `go run -race` complain?
- Did shutdown still flush everything?
