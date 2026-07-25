param(
    [Parameter(Position = 0)]
    [string]$Command = "help",

    [Parameter(Position = 1)]
    [string]$Lab = ""
)

$ErrorActionPreference = "Stop"

function Find-LabDir($Root, $Num) {
    if ([string]::IsNullOrWhiteSpace($Num)) {
        throw "Lab number required, e.g. 010"
    }
    $dir = Get-ChildItem -Directory $Root | Where-Object { $_.Name -like "$Num`_*" } | Select-Object -First 1
    if (-not $dir) {
        throw "No lab $Num in $Root"
    }
    return $dir
}

function Run-Go($ArgsList) {
    & go @ArgsList
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

switch ($Command) {
    "help" {
        Write-Host "Windows helper for Go Concurrency Lab 200"
        Write-Host ""
        Write-Host "Usage:"
        Write-Host "  powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 list"
        Write-Host "  powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 list-debug"
        Write-Host "  powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 run-lab 010"
        Write-Host "  powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 race-lab 010"
        Write-Host "  powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 run-buggy 001"
        Write-Host "  powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 run-fixed 001"
        Write-Host "  powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 race-fixed 001"
        Write-Host "  powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 compile-labs"
        Write-Host "  powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 compile-fixed"
        Write-Host "  powershell -ExecutionPolicy Bypass -File scripts\windows.ps1 fmt"
    }
    "list" {
        Get-ChildItem -Directory labs | Sort-Object Name | ForEach-Object { "labs/$($_.Name)" }
    }
    "list-debug" {
        Get-ChildItem -Directory debugging | Sort-Object Name | ForEach-Object { "debugging/$($_.Name)" }
    }
    "fmt" {
        Get-ChildItem -Recurse -Filter *.go | ForEach-Object {
            & gofmt -w $_.FullName
            if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
        }
    }
    "compile-labs" {
        Get-ChildItem -Directory labs | Sort-Object Name | ForEach-Object {
            $p = "./labs/$($_.Name)"
            Write-Host "==> $p"
            Run-Go @("test", $p)
        }
    }
    "compile-fixed" {
        Get-ChildItem -Directory debugging | Sort-Object Name | ForEach-Object {
            $p = "./debugging/$($_.Name)/fixed"
            Write-Host "==> $p"
            Run-Go @("test", $p)
        }
    }
    "run-lab" {
        $d = Find-LabDir "labs" $Lab
        $p = "./labs/$($d.Name)"
        Write-Host "==> $p"
        Run-Go @("run", $p)
    }
    "race-lab" {
        $d = Find-LabDir "labs" $Lab
        $p = "./labs/$($d.Name)"
        Write-Host "==> race $p"
        Run-Go @("run", "-race", $p)
    }
    "run-buggy" {
        $d = Find-LabDir "debugging" $Lab
        $p = "./debugging/$($d.Name)/buggy"
        Write-Host "==> $p"
        Run-Go @("run", $p)
    }
    "run-fixed" {
        $d = Find-LabDir "debugging" $Lab
        $p = "./debugging/$($d.Name)/fixed"
        Write-Host "==> $p"
        Run-Go @("run", $p)
    }
    "race-fixed" {
        $d = Find-LabDir "debugging" $Lab
        $p = "./debugging/$($d.Name)/fixed"
        Write-Host "==> race $p"
        Run-Go @("run", "-race", $p)
    }
    default {
        throw "Unknown command '$Command'. Use 'help'."
    }
}
