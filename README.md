# Go Concurrency Lab 200

A hands-on interview-prep repository for Go concurrency.

It contains:

- **100 implementation labs** in `labs/`
- **100 debugging/fixing labs** in `debugging/`

The implementation labs cover native Go concurrency patterns and missing/non-native primitives that are useful to understand or implement in Go:

- goroutines, channels, close semantics
- `select`, timeouts, nil channels
- `sync.WaitGroup`, `Mutex`, `RWMutex`, `Cond`, `Once`, `Pool`, `Map`
- atomics and CAS examples
- worker pools, ordered worker pools, fan-in/fan-out, pipelines
- context cancellation, fail-fast patterns, first-success-wins
- batching, rate limiting, token buckets, semaphores
- actor/mailbox patterns, pub/sub, async logging, metrics collectors
- custom primitives: Future/Promise, CountdownLatch, CyclicBarrier, BlockingQueue, Semaphore
- advanced educational examples: lock-free stack and lock-free queue

The debugging labs cover common interview bugs:

- deadlocks
- data races
- goroutine leaks
- channel ownership mistakes
- send/close panics
- context cancellation mistakes
- `WaitGroup` misuse
- mutex/RWMutex mistakes
- semaphore leaks
- `sync.Cond` pitfalls
- atomic misuse


## Added guides

- [CONCEPTS.md](docs/CONCEPTS.md) — explanations for the Go concurrency concepts used across the repo.
- [CONCEPT_TO_LABS.md](docs/CONCEPT_TO_LABS.md) — map from each concept to the relevant implementation and debugging labs.
- [STUDY_PATH.md](docs/STUDY_PATH.md) — 9-day prep path.
- [INTERVIEW_CHECKLIST.md](INTERVIEW_CHECKLIST.md) — quick checklist for live coding.
- [WINDOWS.md](WINDOWS.md) — Windows usage instructions.
- [Makefile.win](Makefile.win) and [scripts/windows.ps1](scripts/windows.ps1) — Windows-friendly runners.

Windows examples:

```powershell
make -f Makefile.win list
make -f Makefile.win run-lab LAB=010
make -f Makefile.win run-fixed LAB=001

# Without make:
powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 run-lab 010
```

## Recommended workflow

```bash
make list
make run-lab LAB=001
make run-lab LAB=010
make race-lab LAB=020

make list-debug
make run-buggy LAB=001
make run-fixed LAB=001
```

Compile checks:

```bash
make compile-labs
make compile-fixed
```

Do **not** assume all `buggy/` examples are safe to run as part of a full tree; some intentionally panic/recover, time out, or demonstrate bad behavior.

## How to use this for an interview

For each lab:

1. Read the README.
2. Run the sample.
3. Explain aloud:
   - who owns each channel,
   - who closes it,
   - what can block,
   - where cancellation happens,
   - whether shared state exists,
   - whether order matters.
4. Modify the tweak knobs.
5. Re-implement the pattern from scratch without looking.

## Highest-yield interview labs

Start here if time is short:

- `labs/010_*` fixed worker pool
- `labs/011_*` ordered worker pool
- `labs/012_*` bounded concurrency with semaphore
- `labs/015_*` fan-in merge
- `labs/017_*` cancelable pipeline
- `labs/029_*` fail-fast worker pool
- `labs/030_*` first-success-wins
- `labs/034_*` future/promise
- `labs/035_*` countdown latch
- `labs/043_*` lock-free queue
- `labs/044_*` errgroup-like group
- `labs/049_*` mini node validation simulator

Debugging must-do:

- `debugging/001_*` WaitGroup Add misuse
- `debugging/004_*` range over unclosed channel
- `debugging/005_*` send on closed channel
- `debugging/008_*` data race counter
- `debugging/009_*` concurrent map writes
- `debugging/012_*` RWMutex upgrade deadlock
- `debugging/019_*` blocking send after cancellation
- `debugging/026_*` first-result goroutine leak

## Interview mantra

> Start with the simplest correct version. Clarify ordering, error behavior, cancellation, and bounded concurrency before coding.
