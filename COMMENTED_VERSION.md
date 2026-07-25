# Commented Teaching Version

This version adds teaching comments directly inside the Go source files.

What the comments explain:

- what each lab demonstrates
- what each goroutine is responsible for
- which goroutine owns and closes each channel
- how `WaitGroup`, `select`, `context`, mutexes, atomics, and channels are being used
- where blocking, backpressure, cancellation, races, deadlocks, and leaks can happen
- why each buggy debugging lab is broken and what the fixed version changes

Recommended usage:

1. Read the comments first.
2. Predict the output or failure mode.
3. Run the program.
4. Tweak buffer sizes, worker counts, sleep durations, cancellation timing, and lock placement.
5. For debugging labs, run the buggy version first, explain the issue, then compare with the fixed version.

Useful commands:

```bash
make list
make run-lab LAB=010
make run-buggy LAB=001
make run-fixed LAB=001
go run -race ./debugging/014_data_race_counter/buggy
```

Windows:

```powershell
make -f Makefile.win list
make -f Makefile.win run-lab LAB=010
powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 run-lab 010
```
