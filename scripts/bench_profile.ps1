param(
    [Parameter(Mandatory = $true)]
    [string]$Name,

    [ValidateSet("go")]
    [string]$Backend = "go",

    [ValidateRange(1, 1000000)]
    [int]$Repeat = 10,

    [string[]]$List = @(),

    [switch]$KeepArtifacts
)

$scriptPath = $MyInvocation.MyCommand.Path
$rootDir = Split-Path -Parent $scriptPath
$rootDir = Split-Path -Parent $rootDir
$env:BAZIC_HOME = $rootDir

. (Join-Path $rootDir "scripts\bench_manifest.ps1")

function Add-PprofWrapper {
    param(
        [Parameter(Mandatory = $true)]
        [string]$SourcePath,

        [Parameter(Mandatory = $true)]
        [string]$DestPath,

        [Parameter(Mandatory = $true)]
        [string]$ProfileFileName,

        [Parameter(Mandatory = $true)]
        [int]$RunCount
    )

    $src = Get-Content -Raw $SourcePath
    $src = $src.Replace('"runtime"', "`"runtime`"`r`n`t`"runtime/pprof`"")
    $src = [regex]::Replace($src, 'func main\(\) \{', 'func bazicMain() {', 1)

    $wrapper = @"

func main() {
	f, err := os.Create("$ProfileFileName")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := pprof.StartCPUProfile(f); err != nil {
		panic(err)
	}
	defer pprof.StopCPUProfile()
	for i := 0; i < $RunCount; i++ {
		bazicMain()
	}
}
"@

    Set-Content $DestPath ($src + $wrapper)
}

$benchManifest = Get-BenchManifest $rootDir
$entry = Get-BenchEntry $benchManifest $Name

$tempDir = Join-Path ([System.IO.Path]::GetTempPath()) ("bazic-bench-profile-" + [guid]::NewGuid().ToString("N"))
$null = New-Item -ItemType Directory -Path $tempDir -Force

$builtExe = Join-Path $tempDir ($entry.Name + ".exe")
$generatedGo = Join-Path $tempDir "generated_from_bazic.go"
$profiledGo = Join-Path $tempDir "profile_main.go"
$profiledExe = Join-Path $tempDir "profiled.exe"
$profileFileName = "cpu.pprof"
$profileFile = Join-Path $tempDir $profileFileName
$listSymbols = New-Object System.Collections.Generic.List[string]
foreach ($item in $List) {
    foreach ($piece in ($item -split ",")) {
        $trimmed = $piece.Trim()
        if ($trimmed -ne "") {
            $listSymbols.Add($trimmed)
        }
    }
}

try {
    Write-Host "== Focused runtime profile =="
    Write-Host ("benchmark : {0}" -f $entry.Name)
    Write-Host ("backend   : {0}" -f $Backend)
    Write-Host ("repeat    : {0}" -f $Repeat)
    Write-Host ("path      : {0}" -f $entry.Path)
    Write-Host ("work dir  : {0}" -f $tempDir)

    & go run ./cmd/bazc build $entry.Path -keep-go -o $builtExe 2>$null
    if ($LASTEXITCODE -ne 0) {
        throw ("failed to build benchmark '{0}'" -f $entry.Name)
    }
    if (-not (Test-Path $generatedGo)) {
        throw ("expected generated Go file at '{0}'" -f $generatedGo)
    }

    Add-PprofWrapper -SourcePath $generatedGo -DestPath $profiledGo -ProfileFileName $profileFileName -RunCount $Repeat

    & go build -o $profiledExe $profiledGo
    if ($LASTEXITCODE -ne 0) {
        throw ("failed to build profiled Go benchmark for '{0}'" -f $entry.Name)
    }

    Push-Location $tempDir
    try {
        & $profiledExe | Out-Null
    } finally {
        Pop-Location
    }
    if (-not (Test-Path $profileFile)) {
        throw ("expected profile output at '{0}'" -f $profileFile)
    }

    Write-Host ""
    & go tool pprof -top $profiledExe $profileFile

    foreach ($symbol in $listSymbols) {
        Write-Host ""
        Write-Host ("== list: {0} ==" -f $symbol)
        & go tool pprof ("-list={0}" -f $symbol) $profiledExe $profileFile
    }
} finally {
    if ($KeepArtifacts) {
        Write-Host ""
        Write-Host ("kept artifacts in {0}" -f $tempDir)
    } else {
        Remove-Item -Recurse -Force $tempDir -ErrorAction SilentlyContinue
    }
}
