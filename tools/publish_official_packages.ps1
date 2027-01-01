<#
.SYNOPSIS
    Publish all 16 official Bazic-Lang packages in ./packages/* to any live axiom-registry URL.
.EXAMPLE
    .\tools\publish_official_packages.ps1 -RegistryUrl "https://axiom-registry.onrender.com" -Token "YOUR_SECRET"
#>
param(
    [Parameter(Mandatory=$true)][string]$RegistryUrl,
    [string]$Token = $env:AXIOM_REGISTRY_TOKEN
)
$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
$PkgsDir = Join-Path $RepoRoot "packages"
$AxiomBin = Join-Path $env:USERPROFILE ".bazic\bin\axiom-pm.exe"
if (-not (Test-Path $AxiomBin)) { $AxiomBin = "axiom-pm" }

Get-ChildItem $PkgsDir -Directory | ForEach-Object {
    Write-Host "Publishing $($_.Name) -> $RegistryUrl ..." -ForegroundColor Yellow
    Push-Location $_.FullName
    try {
        if ($Token) {
            $env:AXIOM_REGISTRY_TOKEN = $Token
        }
        & $AxiomBin publish --registry $RegistryUrl
    } finally {
        Pop-Location
    }
}
Write-Host "Done publishing official packages!" -ForegroundColor Green
