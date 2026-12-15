<#
.SYNOPSIS
    Official Bazic-Lang One-Line Windows Installer (PowerShell)
.EXAMPLE
    .\install.ps1 -SourceDir .\dist\bazic-windows-amd64
    .\install.ps1 -Version v1.0.0 -Repo baziclang/baziclang
#>
param(
    [string]$Version = "latest",
    [string]$Repo = "baziclang/baziclang",
    [string]$SourceDir = "",
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA "BazicLang")
)

$ErrorActionPreference = "Stop"
Write-Host "Installing Bazic-Lang into $InstallDir..." -ForegroundColor Cyan

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
$binDir = Join-Path $InstallDir "bin"
New-Item -ItemType Directory -Force -Path $binDir | Out-Null

if ($SourceDir -ne "") {
    if (-not (Test-Path $SourceDir)) { throw "SourceDir not found: $SourceDir" }
    foreach ($exe in @("bazic.exe", "bazc.exe", "bazlsp.exe", "axiom-pm.exe", "axiom-registry.exe")) {
        $srcExe = Join-Path $SourceDir $exe
        if (Test-Path $srcExe) { Copy-Item -Force $srcExe (Join-Path $binDir $exe) }
    }
    foreach ($folder in @("std", "runtime")) {
        $srcFolder = Join-Path $SourceDir $folder
        if (Test-Path $srcFolder) {
            $dstFolder = Join-Path $InstallDir $folder
            if (Test-Path $dstFolder) { Remove-Item -Recurse -Force $dstFolder }
            Copy-Item -Recurse -Force $srcFolder $dstFolder
        }
    }
} else {
    $tag = $Version
    if ($tag -eq "latest") {
        $rel = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest"
        $tag = $rel.tag_name
    }
    $url = "https://github.com/$Repo/releases/download/$tag/bazic-$tag-windows-amd64.zip"
    $tmpZip = Join-Path $env:TEMP "bazic-$tag-windows-amd64.zip"
    $tmpExtract = Join-Path $env:TEMP "bazic-install-$tag"
    Write-Host "Downloading $url..."
    Invoke-WebRequest -Uri $url -OutFile $tmpZip -UseBasicParsing
    if (Test-Path $tmpExtract) { Remove-Item -Recurse -Force $tmpExtract }
    Expand-Archive -Path $tmpZip -DestinationPath $tmpExtract -Force
    & $PSCommandPath -SourceDir $tmpExtract -InstallDir $InstallDir
    Remove-Item -Force -ErrorAction SilentlyContinue $tmpZip
    Remove-Item -Recurse -Force -ErrorAction SilentlyContinue $tmpExtract
    return
}

[Environment]::SetEnvironmentVariable("BAZIC_HOME", $InstallDir, "User")
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (-not ($userPath -split ";" | Where-Object { $_ -ieq $binDir })) {
    $newPath = if ($userPath) { "$userPath;$binDir" } else { $binDir }
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    Write-Host "Added $binDir to user PATH." -ForegroundColor Green
}

Write-Host "Bazic-Lang installed successfully! Open a new terminal and run: bazic version" -ForegroundColor Green
