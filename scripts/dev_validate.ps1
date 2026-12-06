param(
    [ValidateSet("quick", "full", "release")]
    [string]$Mode = "full",

    [switch]$Json,

    [string]$JsonOut
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$scriptPath = $MyInvocation.MyCommand.Path
$repoRoot = Split-Path -Parent $scriptPath
$repoRoot = Split-Path -Parent $repoRoot
$env:BAZIC_HOME = $repoRoot
$validationStartedAt = Get-Date
$script:ValidationSteps = New-Object System.Collections.Generic.List[object]

function Add-StepResult {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Name,

        [Parameter(Mandatory = $true)]
        [string]$Exe,

        [Parameter(Mandatory = $true)]
        [string[]]$Args,

        [Parameter(Mandatory = $true)]
        [string]$Status,

        [Parameter(Mandatory = $true)]
        [datetime]$StartedAt,

        [Parameter(Mandatory = $true)]
        [datetime]$FinishedAt,

        [int]$ExitCode = 0,

        [string]$FailureMessage = ""
    )

    $commandText = if ($Args.Count -gt 0) {
        "{0} {1}" -f $Exe, ($Args -join " ")
    } else {
        $Exe
    }

    $script:ValidationSteps.Add([ordered]@{
        name = $Name
        status = $Status
        command = [ordered]@{
            exe = $Exe
            args = $Args
            text = $commandText
        }
        startedAtUtc = $StartedAt.ToUniversalTime().ToString("o")
        finishedAtUtc = $FinishedAt.ToUniversalTime().ToString("o")
        durationSeconds = [Math]::Round(($FinishedAt - $StartedAt).TotalSeconds, 3)
        exitCode = $ExitCode
        failureMessage = $FailureMessage
    })
}

function New-ValidationSummary {
    param(
        [Parameter(Mandatory = $true)]
        [bool]$Succeeded,

        [string]$FailureMessage = ""
    )

    $finishedAt = Get-Date
    return [ordered]@{
        mode = $Mode
        succeeded = $Succeeded
        failureMessage = $FailureMessage
        repoRoot = $repoRoot
        bazicHome = $env:BAZIC_HOME
        startedAtUtc = $validationStartedAt.ToUniversalTime().ToString("o")
        finishedAtUtc = $finishedAt.ToUniversalTime().ToString("o")
        durationSeconds = [Math]::Round(($finishedAt - $validationStartedAt).TotalSeconds, 3)
        stepCount = $script:ValidationSteps.Count
        steps = $script:ValidationSteps
    }
}

function Write-ValidationSummary {
    param(
        [Parameter(Mandatory = $true)]
        [bool]$Succeeded,

        [string]$FailureMessage = ""
    )

    if (-not $Json -and [string]::IsNullOrWhiteSpace($JsonOut)) {
        return
    }

    $summary = New-ValidationSummary -Succeeded:$Succeeded -FailureMessage $FailureMessage
    $jsonText = $summary | ConvertTo-Json -Depth 6
    if (-not [string]::IsNullOrWhiteSpace($JsonOut)) {
        $jsonDir = Split-Path -Parent $JsonOut
        if (-not [string]::IsNullOrWhiteSpace($jsonDir)) {
            New-Item -ItemType Directory -Force -Path $jsonDir | Out-Null
        }
        Set-Content -LiteralPath $JsonOut -Value $jsonText -Encoding utf8
    }
    if ($Json) {
        Write-Output $jsonText
    }
}

function Invoke-Step {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Name,

        [Parameter(Mandatory = $true)]
        [string]$Exe,

        [Parameter(Mandatory = $true)]
        [string[]]$Args
    )

    Write-Host ""
    Write-Host ("== {0} ==" -f $Name)
    Write-Host ("{0} {1}" -f $Exe, ($Args -join " "))
    $stepStartedAt = Get-Date
    $failureMessage = $null
    $exitCode = 0
    try {
        & $Exe @Args
        if ($null -ne $LASTEXITCODE) {
            $exitCode = $LASTEXITCODE
        }
    } catch {
        $failureMessage = $_.Exception.Message
        if ($null -ne $LASTEXITCODE) {
            $exitCode = $LASTEXITCODE
        } else {
            $exitCode = -1
        }
    }
    $stepFinishedAt = Get-Date
    if (($null -eq $failureMessage) -and ($exitCode -eq 0)) {
        Add-StepResult -Name $Name -Exe $Exe -Args $Args -Status "passed" -StartedAt $stepStartedAt -FinishedAt $stepFinishedAt
        return
    }
    if ([string]::IsNullOrWhiteSpace($failureMessage)) {
        $failureMessage = if ($exitCode -ne 0) {
            "process exited with code $exitCode"
        } else {
            "unknown step failure"
        }
    }
    Add-StepResult -Name $Name -Exe $Exe -Args $Args -Status "failed" -StartedAt $stepStartedAt -FinishedAt $stepFinishedAt -ExitCode $exitCode -FailureMessage $failureMessage
    throw ("step failed: {0}: {1}" -f $Name, $failureMessage)
}

function Get-TrackedBazicLintPaths {
    $gitPath = $null
    try {
        $gitPath = (Get-Command git -ErrorAction Stop).Source
    } catch {
        return @()
    }
    $files = & $gitPath -C $repoRoot ls-files -- '*.bz'
    if ($LASTEXITCODE -ne 0) {
        throw "failed to enumerate tracked Bazic files with git"
    }
    $seen = @{}
    $out = New-Object System.Collections.Generic.List[string]
    foreach ($file in $files) {
        $trimmed = $file.Trim()
        if ($trimmed -eq "") {
            continue
        }
        $parts = $trimmed -split "[/\\]"
        if ($parts.Length -eq 0) {
            continue
        }
        $candidate = if ($parts.Length -eq 1) { $trimmed } else { $parts[0] }
        if (-not $seen.ContainsKey($candidate)) {
            $seen[$candidate] = $true
            $out.Add($candidate)
        }
    }
    return $out
}

Push-Location $repoRoot
$validationSucceeded = $false
$validationFailureMessage = ""
try {
    Write-Host ("== Local Validation ({0}) ==" -f $Mode)
    Write-Host ("repo root : {0}" -f $repoRoot)
    Write-Host ("BAZIC_HOME: {0}" -f $env:BAZIC_HOME)

    Invoke-Step "Sync Packages" "go" @("run", "./cmd/bazc", "pkg", "sync")

    Invoke-Step "Compiler Unit Tests" "go" @("test", "./internal/compiler", "-count=1")
    Invoke-Step "LLVM Unit Tests" "go" @("test", "./internal/intrinsics", "./internal/codegenllvm", "-count=1")
    Invoke-Step "Unit Tests" "go" @("test", "./...", "-count=1")
    Invoke-Step "Verify Package Integrity" "go" @("run", "./cmd/bazc", "pkg", "verify")
    Invoke-Step "Formatter Check" "go" @("run", "./cmd/bazc", "fmt", "--check", "./examples")
    $trackedLintPaths = Get-TrackedBazicLintPaths
    if ($trackedLintPaths.Count -gt 0) {
        foreach ($lintPath in $trackedLintPaths) {
            Invoke-Step ("Lint ({0})" -f $lintPath) "go" @("run", "./cmd/bazc", "lint", $lintPath)
        }
    } else {
        Invoke-Step "Lint" "go" @("run", "./cmd/bazc", "lint", ".")
    }

    if ($Mode -eq "quick") {
        $validationSucceeded = $true
        return
    }

    Invoke-Step "Compat Check Script" "powershell" @("-File", ".\scripts\compat_check.ps1", "-Root", ".", "-Target", "v1.0")
    Invoke-Step "Compiler Checks" "go" @("run", "./cmd/bazc", "check", "./examples/phase3/main.bz")
    Invoke-Step "Compiler Checks (Safety)" "go" @("run", "./cmd/bazc", "check", "./examples/phase3/safety.bz")
    Invoke-Step "Compiler Checks (Match)" "go" @("run", "./cmd/bazc", "check", "./examples/phase3/match.bz")
    Invoke-Step "Compiler Checks (Match Expr)" "go" @("run", "./cmd/bazc", "check", "./examples/phase3/match_expr.bz")
    Invoke-Step "Compiler Checks (Compat)" "go" @("run", "./cmd/bazc", "check", "--compat", "v1.0", "./examples/phase3/main.bz")
    Invoke-Step "Bazic Source Tests" "go" @("run", "./cmd/bazc", "test", "./examples/phase3")
    Invoke-Step "Conformance Suite (Go)" "go" @("run", "./cmd/bazc", "test", "./conformance")

    if ($Mode -eq "full") {
        $validationSucceeded = $true
        return
    }

    Invoke-Step "Conformance Suite (LLVM)" "go" @("run", "./cmd/bazc", "test", "./conformance", "--backend", "llvm")
    Invoke-Step "Runtime Bench Gate (LLVM vs Go Ratio)" "powershell" @("-File", ".\scripts\bench_gate.ps1", "-Backend", "llvm")
    Invoke-Step "Bench Baseline Audit (Strict)" "powershell" @("-File", ".\scripts\bench_audit.ps1", "-RequireAll")
    Invoke-Step "Alpha Reference App CLI Build" "go" @("run", "./cmd/bazc", "build", "./examples/apps/cli/main.bz", "-o", "./examples/apps/cli/app-ci")
    Invoke-Step "Alpha Reference App Service Build" "go" @("run", "./cmd/bazc", "build", "./examples/apps/service/main.bz", "-o", "./examples/apps/service/app-ci")
    Invoke-Step "Alpha Reference App Web WASM Build" "go" @("run", "./cmd/bazc", "build", "./examples/web/app.bz", "--target", "wasm", "-o", "./examples/web/app.wasm")
    Invoke-Step "Runtime Smoke Test" "go" @("run", "./cmd/bazc", "run", "./examples/phase3/main.bz")
    Invoke-Step "Native Build Smoke Test" "go" @("run", "./cmd/bazc", "build", "./examples/phase3/main.bz", "-o", "./examples/phase3/app-ci")
    Invoke-Step "LLVM Build Smoke Test" "go" @("run", "./cmd/bazc", "build", "./examples/phase3/main.bz", "--backend", "llvm", "-o", "./examples/phase3/app-llvm-ci")
    Invoke-Step "LLVM Emit Smoke Test" "go" @("run", "./cmd/bazc", "emit-llvm", "./examples/phase3/main.bz", "-o", "./examples/phase3/main.ll", "--check")
    Invoke-Step "SBOM" "go" @("run", "./cmd/bazc", "pkg", "sbom", "-o", "./bazic.sbom.json")

    $validationSucceeded = $true
}
catch {
    $validationFailureMessage = $_.Exception.Message
    throw
}
finally {
    Write-ValidationSummary -Succeeded:$validationSucceeded -FailureMessage $validationFailureMessage
    Pop-Location
}
