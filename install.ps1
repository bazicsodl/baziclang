<#
.SYNOPSIS
    One-command Windows installer for Bazic-Lang v1.1.0.
    - When run via `irm .../install.ps1 | iex` (remote user), downloads the prebuilt
      Windows x64 GitHub Release zip (ZERO Go required!).
    - When run inside a local git checkout of Bazic-Lang, builds fresh from source.
    - Auto-detects Clang or installs LLVM via winget if missing.
#>
param(
    [string]$InstallDir = "$env:USERPROFILE\.bazic",
    [string]$ReleaseUrl = "https://github.com/bazicsodl/baziclang-/releases/latest/download/bazic-windows-amd64.zip",
    [switch]$FromSource
)

$ErrorActionPreference = "Stop"
$BinDir = Join-Path $InstallDir "bin"
$StdDst = Join-Path $InstallDir "std"
$RtDst  = Join-Path $InstallDir "runtime"

Write-Host "==============================================" -ForegroundColor DarkYellow
Write-Host "  Bazic-Lang v1.1.0 Windows Installer         " -ForegroundColor DarkYellow
Write-Host "==============================================" -ForegroundColor DarkYellow

New-Item -ItemType Directory -Force -Path $BinDir, $StdDst, $RtDst | Out-Null

$LocalRepo = $false
if ($PSScriptRoot -and (Test-Path (Join-Path $PSScriptRoot "cmd\bazic\main.go"))) {
    $LocalRepo = $true
}

if ($LocalRepo -or $FromSource) {
    $RepoRoot = if ($PSScriptRoot) { $PSScriptRoot } else { (Get-Location).Path }
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
        throw "Go 1.22+ is required to build from source. Run without -FromSource to install prebuilt binaries."
    }
    Write-Host "[1/4] Building bazic, bazlsp, axiom-pm, and axiom-registry from source..." -ForegroundColor Yellow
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
} else {
    Write-Host "[1/4] Downloading prebuilt Bazic-Lang Windows x64 bundle (no Go required)..." -ForegroundColor Yellow
    $tmpZip = Join-Path $env:TEMP ("bazic-win-" + [Guid]::NewGuid().ToString("N") + ".zip")
    $tmpDir = Join-Path $env:TEMP ("bazic-win-" + [Guid]::NewGuid().ToString("N"))
    try {
        Invoke-WebRequest -Uri $ReleaseUrl -OutFile $tmpZip -UseBasicParsing
        Write-Host "[2/4] Extracting binaries, std/, and runtime/ into $InstallDir..." -ForegroundColor Yellow
        Expand-Archive -Path $tmpZip -DestinationPath $tmpDir -Force
        $bundleRoot = Get-ChildItem -Path $tmpDir -Directory | Select-Object -First 1
        $srcRoot = if ($bundleRoot) { $bundleRoot.FullName } else { $tmpDir }
        foreach ($exe in @("bazic.exe", "bazc.exe", "bazlsp.exe", "axiom-pm.exe", "axiom-registry.exe")) {
            $p = Join-Path $srcRoot $exe
            if (Test-Path $p) { Copy-Item $p (Join-Path $BinDir $exe) -Force }
        }
        if (Test-Path (Join-Path $srcRoot "std")) {
            Copy-Item (Join-Path $srcRoot "std\*") $StdDst -Recurse -Force
        }
        if (Test-Path (Join-Path $srcRoot "runtime")) {
            Copy-Item (Join-Path $srcRoot "runtime\*") $RtDst -Recurse -Force
        }
    } finally {
        Remove-Item $tmpZip -Force -ErrorAction SilentlyContinue
        Remove-Item $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}

Write-Host "[3/4] Configuring BAZIC_HOME, PATH, and LLVM Clang toolchain..." -ForegroundColor Yellow
[Environment]::SetEnvironmentVariable("BAZIC_HOME", $InstallDir, "User")
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (-not $userPath) { $userPath = "" }
$parts = $userPath -split ";" | Where-Object { $_ -ne "" }
if ($parts -notcontains $BinDir) {
    [Environment]::SetEnvironmentVariable("Path", (($parts + $BinDir) -join ";"), "User")
    Write-Host "Added $BinDir to User PATH." -ForegroundColor Green
} else {
    Write-Host "$BinDir is already on User PATH." -ForegroundColor Gray
}

$clangFound = $null
foreach ($c in @(
    (Join-Path $InstallDir "toolchain\bin\clang.exe"),
    (Join-Path $InstallDir "toolchain\bin\clang.cmd"),
    "C:\msys64\ucrt64\bin\clang.exe",
    "C:\Program Files\LLVM\bin\clang.exe"
)) {
    if (Test-Path $c) { $clangFound = $c; break }
}
if (-not $clangFound) {
    $cmdClang = Get-Command clang -ErrorAction SilentlyContinue
    if ($cmdClang) { $clangFound = $cmdClang.Source }
}
if (-not $clangFound) {
    Write-Host "No system Clang found - installing Bazic's self-contained portable toolchain (no admin/VS/Go required)..." -ForegroundColor Yellow
    $env:BAZIC_HOME = $InstallDir
    & (Join-Path $BinDir "bazic.exe") toolchain install
    if (Test-Path (Join-Path $InstallDir "toolchain\bin\clang.cmd")) {
        $clangFound = Join-Path $InstallDir "toolchain\bin\clang.cmd"
    }
}
if ($clangFound) {
    [Environment]::SetEnvironmentVariable("BAZIC_CLANG", $clangFound, "User")
    Write-Host "Configured BAZIC_CLANG = $clangFound" -ForegroundColor Green
} else {
    Write-Host "Note: Run 'bazic toolchain install' to set up the self-contained native compiler toolchain." -ForegroundColor Yellow
}

Write-Host "[4/4] Verifying installation..." -ForegroundColor Yellow
& (Join-Path $BinDir "bazic.exe") version
Write-Host ""
Write-Host "Bazic-Lang v1.1.0 installed successfully!" -ForegroundColor Green
Write-Host "Open a new terminal and try:" -ForegroundColor Cyan
Write-Host "  bazic doctor"
Write-Host "  bazic new web my-app"
