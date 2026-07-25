# 9-Day Go Concurrency Study Path

This is optimized for a CoreWeave-style concurrency interview.

## Day 1 — Goroutines, channels, close discipline
Study:
- `docs/CONCEPTS.md`: sections 2–9
Run:
- labs 001–005, 089–092
Fix:
- debugging 001–007

## Day 2 — `select`, timeouts, tickers, nil channels
Study:
- sections 10–16
Run:
- labs 006–009, 081–084
Fix:
- debugging 014, 025, 027

## Day 3 — WaitGroup, worker pools, ordered results
Study:
- sections 17–20
Run:
- labs 010–012, 050–055, 078
Fix:
- debugging 001–004, 017–018, 029–032

## Day 4 — context cancellation and fail-fast behavior
Study:
- sections 27, 30–33, 80
Run:
- labs 017, 019, 027–030, 052–053, 085, 096, 099
Fix:
- debugging 015–019, 026, 043–047

## Day 5 — pipelines, fan-in/fan-out, batching, rate limiting
Study:
- sections 22–29, 34–35
Run:
- labs 013–019, 031, 055–057, 079–080, 086–088, 097
Fix:
- debugging 019, 025–027, 047, 053–055

## Day 6 — mutexes, maps, sharding, atomics
Study:
- sections 38–48, 66, 74–75
Run:
- labs 020–023, 041–043, 058–062, 070–072, 094–095
Fix:
- debugging 008–013, 021, 028, 036–041, 049, 056

## Day 7 — Cond, Once, Pool, custom primitives
Study:
- sections 49–57, 85–88, 96
Run:
- labs 024–026, 034–038, 063–067, 093
Fix:
- debugging 020–024, 048–052

## Day 8 — schedulers, singleflight, logging, platform-style labs
Study:
- sections 58–69, 91–93, 97–100
Run:
- labs 039–040, 044–049, 068–069, 073–077, 098–100
Fix:
- debugging 057–100 selectively

## Day 9 — mock interview day
Do from scratch without looking:
- fixed worker pool
- ordered worker pool
- fail-fast worker pool with context
- first-success-wins with no goroutine leak
- fan-in merge
- blocking queue with Cond
- singleflight-style duplicate suppression
- one debugging lab from each bug family

During every solution, explain:
- goroutine lifecycle
- channel ownership
- close timing
- cancellation path
- shared state protection
- ordering requirements
