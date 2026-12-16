param(
    [Parameter(Mandatory = $true)]
    [string]$CloudBaseUrl,
    [string]$Model = "bazic-coder",
    [string]$ApiKey = ""
)

$ErrorActionPreference = "Stop"
$url = $CloudBaseUrl.Trim().TrimEnd("/")
if (-not $url.EndsWith("/v1")) {
    $url = "$url/v1"
}

$payload = @{
    provider = "custom"
    baseUrl  = $url
    model    = $Model
    apiKey   = $ApiKey
} | ConvertTo-Json

Write-Host "Connecting Bazic Studio to $url (model: $Model)..." -ForegroundColor DarkYellow
$res = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:4170/api/settings" -ContentType "application/json" -Body $payload -TimeoutSec 10
Write-Host "Connected! Bazic Studio is now powered by your $0 cloud-hosted model." -ForegroundColor Green
Write-Output ($res | ConvertTo-Json -Compress)
