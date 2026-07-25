# Interview Coding Checklist

Before coding, clarify:

1. Should results preserve input order?
2. Should the first error cancel the rest, or collect all results/errors?
3. Is concurrency bounded? If yes, what limit?
4. Are timeouts/deadlines required?
5. Can partial results be returned?
6. Who owns cancellation?
7. Is the work CPU-bound, I/O-bound, or external-system-bound?
8. Is shared state required, or can state be channel-owned?

While coding, check:

1. `WaitGroup.Add` happens before `go`.
2. `defer wg.Done()` is at the top of each worker.
3. Only the producer/owner closes a channel.
4. Results channel closes after all senders are done.
5. Blocking sends also observe cancellation if receiver may stop.
6. Shared maps/slices/counters are protected or owned by one goroutine.
7. Semaphore tokens are released with `defer`.
8. Tickers are stopped.
9. Context cancel functions are called.
10. There is no `select default` busy loop.

After coding, say:

- where goroutines exit,
- what can block,
- why channels close safely,
- how cancellation propagates,
- how races are avoided,
- whether order is preserved.
