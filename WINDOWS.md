# Windows usage

You have two options on Windows.

## Option 1: GNU Make installed

If you have `make` from Chocolatey, Scoop, MSYS2, MinGW, Git Bash, or another toolchain:

```powershell
make -f Makefile.win help
make -f Makefile.win list
make -f Makefile.win run-lab LAB=010
make -f Makefile.win race-lab LAB=010
make -f Makefile.win list-debug
make -f Makefile.win run-buggy LAB=001
make -f Makefile.win run-fixed LAB=001
make -f Makefile.win race-fixed LAB=001
```

## Option 2: no Make installed

Use the PowerShell helper directly:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 help
powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 list
powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 run-lab 010
powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 race-lab 010
powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 list-debug
powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 run-buggy 001
powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 run-fixed 001
powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 race-fixed 001
```

## Notes

- The `buggy/` exercises are intentionally broken; run them one by one.
- Use `go run -race` / `race-lab` / `race-fixed` heavily for data-race exercises.
- Prefer PowerShell from the repository root directory.
