param(
    [string]$OutDir = "dist\\release",
    [string]$PackageDir = "dist\\packages",
    [switch]$RequireMsi
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$root = Split-Path -Parent $root
$root = Split-Path -Parent $root
Set-Location $root

function Assert-PathExists {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Path,

        [Parameter(Mandatory = $true)]
        [string]$Description
    )

    if (-not (Test-Path $Path)) {
        throw ("missing {0}: {1}" -f $Description, $Path)
    }
}

function Get-ChecksumEntries {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Path
    )

    $entries = @{}
    foreach ($line in Get-Content $Path) {
        $trimmed = $line.Trim()
        if ($trimmed -eq "") {
            continue
        }
        if ($trimmed -notmatch '^([0-9a-fA-F]{64})\s+(.+)$') {
            throw ("invalid checksum line: {0}" -f $line)
        }
        $key = $Matches[2].Replace("\", "/")
        $entries[$key] = $Matches[1].ToLower()
    }
    return $entries
}

function Assert-Checksummed {
    param(
        [Parameter(Mandatory = $true)]
        [hashtable]$Entries,

        [Parameter(Mandatory = $true)]
        [string]$Path
    )

    $fullPath = Join-Path $root $Path
    Assert-PathExists -Path $fullPath -Description $Path
    $normalizedPath = $Path.Replace("\", "/")
    if (-not $Entries.ContainsKey($normalizedPath)) {
        throw ("missing checksum entry for {0}" -f $Path)
    }
    $actual = (Get-FileHash -Algorithm SHA256 $fullPath).Hash.ToLower()
    $expected = $Entries[$normalizedPath]
    if ($actual -ne $expected) {
        throw ("checksum mismatch for {0}" -f $Path)
    }
}

$targets = @(
    @{ Name = "windows-amd64"; Ext = ".exe" },
    @{ Name = "linux-amd64"; Ext = "" },
    @{ Name = "darwin-amd64"; Ext = "" },
    @{ Name = "darwin-arm64"; Ext = "" }
)

foreach ($target in $targets) {
    $targetDir = Join-Path $OutDir $target.Name
    Assert-PathExists -Path $targetDir -Description ("release target {0}" -f $target.Name)
    Assert-PathExists -Path (Join-Path $targetDir ("bazic" + $target.Ext)) -Description ("{0} bazic binary" -f $target.Name)
    Assert-PathExists -Path (Join-Path $targetDir ("bazc" + $target.Ext)) -Description ("{0} bazc binary" -f $target.Name)
    Assert-PathExists -Path (Join-Path $targetDir ("bazlsp" + $target.Ext)) -Description ("{0} bazlsp binary" -f $target.Name)
    Assert-PathExists -Path (Join-Path $targetDir "std") -Description ("{0} std dir" -f $target.Name)
    Assert-PathExists -Path (Join-Path $targetDir "runtime") -Description ("{0} runtime dir" -f $target.Name)
}

$requiredPackageArtifacts = @(
    "dist/packages/bazic-windows-amd64.zip",
    "dist/packages/bazic-linux-amd64.tar.gz",
    "dist/packages/bazic-darwin-amd64.tar.gz",
    "dist/packages/bazic-darwin-arm64.tar.gz",
    "dist/packages/SHA256SUMS.txt",
    "dist/packages/VERIFY_CHECKSUMS_WINDOWS.txt",
    "dist/packages/RELEASE_MANIFEST.txt",
    "dist/release/bazic.sbom.json"
)

if ($RequireMsi) {
    $requiredPackageArtifacts += "dist/packages/bazic-windows-amd64.msi"
}

foreach ($artifact in $requiredPackageArtifacts) {
    Assert-PathExists -Path $artifact -Description $artifact
}

$checksumEntries = Get-ChecksumEntries -Path "dist/packages/SHA256SUMS.txt"
$checksummedArtifacts = @(
    "dist/packages/bazic-windows-amd64.zip",
    "dist/packages/bazic-linux-amd64.tar.gz",
    "dist/packages/bazic-darwin-amd64.tar.gz",
    "dist/packages/bazic-darwin-arm64.tar.gz",
    "dist/release/bazic.sbom.json"
)
if ($RequireMsi) {
    $checksummedArtifacts += "dist/packages/bazic-windows-amd64.msi"
}
foreach ($artifact in $checksummedArtifacts) {
    Assert-Checksummed -Entries $checksumEntries -Path $artifact
}

$verifyText = Get-Content "dist/packages/VERIFY_CHECKSUMS_WINDOWS.txt" -Raw
if ($verifyText -notmatch "SHA256SUMS\.txt") {
    throw "VERIFY_CHECKSUMS_WINDOWS.txt does not reference SHA256SUMS.txt"
}

$manifestText = Get-Content "dist/packages/RELEASE_MANIFEST.txt" -Raw
foreach ($artifact in @(
    "bazic-windows-amd64.zip",
    "bazic-linux-amd64.tar.gz",
    "bazic-darwin-amd64.tar.gz",
    "bazic-darwin-arm64.tar.gz",
    "SHA256SUMS.txt",
    "VERIFY_CHECKSUMS_WINDOWS.txt"
)) {
    if ($manifestText -notmatch [Regex]::Escape($artifact)) {
        throw ("release manifest missing artifact entry: {0}" -f $artifact)
    }
}
if ($RequireMsi -and ($manifestText -notmatch [Regex]::Escape("bazic-windows-amd64.msi"))) {
    throw "release manifest missing artifact entry: bazic-windows-amd64.msi"
}

Write-Host "Release artifacts verified."
