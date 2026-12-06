param(
    [Parameter(Mandatory = $true)]
    [string]$Name,

    [ValidateSet("go","llvm")]
    [string]$Backend = "go",

    [int]$Iterations = 9,

    [int]$Warmup = 1
)

$scriptPath = $MyInvocation.MyCommand.Path
$rootDir = Split-Path -Parent $scriptPath
$rootDir = Split-Path -Parent $rootDir
$env:BAZIC_HOME = $rootDir

. (Join-Path $rootDir "scripts\bench_manifest.ps1")

if ($Iterations -lt 1) {
    throw "Iterations must be at least 1"
}
if ($Warmup -lt 0) {
    throw "Warmup must be 0 or greater"
}

$benchManifest = Get-BenchManifest $rootDir
$entry = Get-BenchEntry $benchManifest $Name

function Invoke-BenchOnce {
    param(
        [Parameter(Mandatory = $true)]
        [string]$BenchPath,

        [Parameter(Mandatory = $true)]
        [string]$BenchBackend
    )

    $output = & go run ./cmd/bazc run $BenchPath --backend $BenchBackend 2>$null
    if ($LASTEXITCODE -ne 0) {
        throw ("benchmark '{0}' failed for backend '{1}'" -f $Name, $BenchBackend)
    }

    $timeMs = $output | Where-Object { "$_" -match '^[0-9]+$' } | Select-Object -First 1
    if ($null -eq $timeMs) {
        throw ("benchmark '{0}' for backend '{1}' did not emit a numeric timing" -f $Name, $BenchBackend)
    }

    return [int]$timeMs
}

Write-Host "== Focused runtime benchmark =="
Write-Host ("benchmark : {0}" -f $entry.Name)
Write-Host ("backend   : {0}" -f $Backend)
Write-Host ("path      : {0}" -f $entry.Path)
Write-Host ("warmup    : {0}" -f $Warmup)
Write-Host ("iterations: {0}" -f $Iterations)

for ($i = 0; $i -lt $Warmup; $i++) {
    $null = Invoke-BenchOnce -BenchPath $entry.Path -BenchBackend $Backend
}

$results = New-Object System.Collections.Generic.List[int]
for ($i = 0; $i -lt $Iterations; $i++) {
    $results.Add((Invoke-BenchOnce -BenchPath $entry.Path -BenchBackend $Backend))
}

$sorted = $results | Sort-Object
$min = $sorted[0]
$max = $sorted[$sorted.Count - 1]
$median = $sorted[[int][math]::Floor($sorted.Count / 2)]
$mean = [math]::Round((($results | Measure-Object -Average).Average), 2)

Write-Host ""
Write-Host ("times ms  : {0}" -f (($results | ForEach-Object { $_.ToString() }) -join ", "))
Write-Host ("min       : {0}" -f $min)
Write-Host ("median    : {0}" -f $median)
Write-Host ("mean      : {0}" -f $mean)
Write-Host ("max       : {0}" -f $max)
