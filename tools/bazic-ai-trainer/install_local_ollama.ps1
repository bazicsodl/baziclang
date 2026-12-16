param(
    [string]$GgufPath = ""
)

$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

# 1. Ensure Ollama is installed
if (-not (Get-Command ollama -ErrorAction SilentlyContinue)) {
    Write-Host "Ollama not found. Installing Ollama via winget..." -ForegroundColor Yellow
    winget install -e --id Ollama.Ollama --accept-source-agreements --accept-package-agreements
    Write-Host "Please open a new PowerShell window after Ollama finishes installing and re-run this script." -ForegroundColor Cyan
    exit 0
}

# 2. Locate GGUF file (either passed in or in current folder)
if (-not $GgufPath) {
    $found = Get-ChildItem -Path $PSScriptRoot -Filter "*.gguf" | Select-Object -First 1
    if ($found) {
        $GgufPath = $found.FullName
    }
}

if ($GgufPath -and (Test-Path $GgufPath)) {
    Write-Host "Creating local Ollama model 'bazic-coder' from $GgufPath ..." -ForegroundColor DarkYellow
    $mf = Get-Content "$PSScriptRoot\Modelfile.bazic-coder" -Raw
    $mf = $mf -replace "FROM \./bazic-coder-3b-Q4_K_M\.gguf", "FROM $GgufPath"
    $tmpMf = Join-Path $PSScriptRoot ".Modelfile.generated"
    Set-Content -Path $tmpMf -Value $mf -Encoding UTF8
    ollama create bazic-coder -f $tmpMf
    Remove-Item $tmpMf -Force -ErrorAction SilentlyContinue
    $targetModel = "bazic-coder"
} else {
    Write-Host "No .gguf file found yet. Pulling fast base model 'qwen2.5-coder:3b' for immediate 100% offline use..." -ForegroundColor Yellow
    ollama pull qwen2.5-coder:3b
    $targetModel = "qwen2.5-coder:3b"
}

# 3. Auto-wire Bazic Studio (if running on 127.0.0.1:4170) to 100% local Ollama
try {
    $payload = @{
        provider = "custom"
        baseUrl  = "http://127.0.0.1:11434/v1"
        model    = $targetModel
        apiKey   = ""
    } | ConvertTo-Json
    $res = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:4170/api/settings" -ContentType "application/json" -Body $payload -TimeoutSec 5
    Write-Host "Bazic Studio wired to 100% local Ollama model '$targetModel'!" -ForegroundColor Green
    Write-Output ($res | ConvertTo-Json -Compress)
} catch {
    Write-Host "Model '$targetModel' is ready in Ollama! Start Bazic Studio and set Provider=Custom, BaseURL=http://127.0.0.1:11434/v1, Model=$targetModel." -ForegroundColor Green
}
