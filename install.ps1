<#
.SYNOPSIS
    One-command Windows installer for Bazic-Lang.
    Builds `bazic.exe` from this repository, installs `bazic.exe` + `std/` + `runtime/`
    into `%USERPROFILE%\.bazic`, sets `BAZIC_HOME`, and adds `%USERPROFILE%\.bazic\bin` to User PATH.
#>
param(
    [string]$InstallDir = "$env:USERPROFILE\.bazic"
)

$ErrorActionPreference = "Stop"
$RepoRoot = $PSScriptRoot
$BinDir = Join-Path $InstallDir "bin"
$StdDst = Join-Path $InstallDir "std"
$RtDst  = Join-Path $InstallDir "runtime"

Write-Host "==============================================" -ForegroundColor DarkYellow
Write-Host "  Bazic-Lang Windows Installer (Orange/Black) " -ForegroundColor DarkYellow
Write-Host "==============================================" -ForegroundColor DarkYellow

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw "Go toolchain is required to build bazic.exe from source. Install Go 1.22+ and retry."
}

New-Item -ItemType Directory -Force -Path $BinDir, $StdDst, $RtDst | Out-Null

Write-Host "[1/4] Building bazic.exe, bazlsp.exe, axiom-pm.exe, and axiom-registry.exe..." -ForegroundColor Yellow
Push-Location $RepoRoot
try {
    & go build -o (Join-Path $BinDir "bazic.exe") ./cmd/bazic
    if ($LASTEXITCODE -ne 0) { throw "go build ./cmd/bazic failed" }
    & go build -o (Join-Path $BinDir "bazlsp.exe") ./cmd/bazlsp
    if ($LASTEXITCODE -ne 0) { throw "go build ./cmd/bazlsp failed" }
    & go build -o (Join-Path $BinDir "axiom-pm.exe") ./cmd/axiom-pm
    if ($LASTEXITCODE -ne 0) { throw "go build ./cmd/axiom-pm failed" }
    & go build -o (Join-Path $BinDir "axiom-registry.exe") ./cmd/axiom-registry
    if ($LASTEXITCODE -ne 0) { throw "go build ./cmd/axiom-registry failed" }
} finally {
    Pop-Location
}

Write-Host "[2/4] Installing std/ and runtime/ into $InstallDir..." -ForegroundColor Yellow
Copy-Item -Path (Join-Path $RepoRoot "std\*") -Destination $StdDst -Recurse -Force
Copy-Item -Path (Join-Path $RepoRoot "runtime\*") -Destination $RtDst -Recurse -Force

Write-Host "[3/4] Setting BAZIC_HOME and updating User PATH..." -ForegroundColor Yellow
[Environment]::SetEnvironmentVariable("BAZIC_HOME", $InstallDir, "User")
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (-not $userPath) { $userPath = "" }
$parts = $userPath -split ";" | Where-Object { $_ -ne "" }
if ($parts -notcontains $BinDir) {
    $newPath = ($parts + $BinDir) -join ";"
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    Write-Host "Added $BinDir to User PATH." -ForegroundColor Green
} else {
    Write-Host "$BinDir is already on User PATH." -ForegroundColor Gray
}

# Detect MSYS2/LLVM clang if present and set BAZIC_CLANG if not already set
if (-not [Environment]::GetEnvironmentVariable("BAZIC_CLANG", "User")) {
    foreach ($c in @("C:\msys64\ucrt64\bin\clang.exe", "C:\Program Files\LLVM\bin\clang.exe")) {
        if (Test-Path $c) {
            [Environment]::SetEnvironmentVariable("BAZIC_CLANG", $c, "User")
            Write-Host "Detected LLVM clang at $c -> set BAZIC_CLANG." -ForegroundColor Green
            break
        }
    }
}

Write-Host "[4/4] Verifying installation..." -ForegroundColor Yellow
& (Join-Path $BinDir "bazic.exe") version
Write-Host ""
Write-Host "Bazic-Lang installed successfully!" -ForegroundColor Green
Write-Host "Open a new terminal and try:" -ForegroundColor Cyan
Write-Host "  bazic doctor"
Write-Host "  bazic new web my-app"
