# Delala API smoke test (Windows PowerShell version).
#
# This is a reduced native-PowerShell version of scripts/smoke-test.sh.
# For the full journey (broker, property, favorites, inquiries, game,
# admin), run the bash version under Git Bash or WSL:
#   bash scripts/smoke-test.sh
#
# Usage (from the repo root):
#   .\scripts\smoke-test.ps1
#   $env:API_BASE_URL = "http://localhost:8080/api/v1"; .\scripts\smoke-test.ps1
#
# If script execution is blocked, allow it for this session only:
#   Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass

$ErrorActionPreference = "Continue"

$ApiBase = if ($env:API_BASE_URL) { $env:API_BASE_URL.TrimEnd("/") } else { "http://localhost:8080/api/v1" }
$HealthUrl = if ($env:HEALTH_URL) { $env:HEALTH_URL } else { ($ApiBase -replace "/api/v1$", "") + "/health" }
$Password = "SmokeTest123!"

$runId = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$suffix = "{0:D8}" -f ($runId % 100000000)
$buyerPhone = "+2519$suffix"
$buyerEmail = "smoke-buyer-$runId@example.com"

$script:Pass = 0
$script:Fail = 0

function Report($name, $ok, $detail = "") {
    if ($ok) {
        $script:Pass++
        Write-Host "PASS  $name"
    } else {
        $script:Fail++
        Write-Host "FAIL  $name"
        if ($detail) { Write-Host "      $detail" }
    }
}

function Invoke-Api($method, $url, $token = "", $body = $null) {
    $headers = @{ "Content-Type" = "application/json" }
    if ($token) { $headers["Authorization"] = "Bearer $token" }
    $params = @{
        Method      = $method
        Uri         = $url
        Headers     = $headers
        TimeoutSec  = 20
    }
    if ($null -ne $body) { $params["Body"] = ($body | ConvertTo-Json -Depth 5) }
    try {
        $response = Invoke-WebRequest @params -UseBasicParsing
        $json = $null
        if ($response.Content) { $json = $response.Content | ConvertFrom-Json }
        return @{ Status = [int]$response.StatusCode; Json = $json }
    } catch {
        $status = 0
        if ($_.Exception.Response) { $status = [int]$_.Exception.Response.StatusCode }
        return @{ Status = $status; Json = $null; Error = $_.Exception.Message }
    }
}

Write-Host "Delala smoke test (PowerShell, reduced)"
Write-Host "  API:    $ApiBase"
Write-Host "  Health: $HealthUrl"
Write-Host ""

$r = Invoke-Api "GET" $HealthUrl
Report "health check" ($r.Status -eq 200) "HTTP $($r.Status) $($r.Error)"

$r = Invoke-Api "POST" "$ApiBase/auth/register" "" @{
    fullName    = "Smoke Buyer"
    phoneNumber = $buyerPhone
    email       = $buyerEmail
    password    = $Password
    role        = "CUSTOMER"
}
Report "register buyer" ($r.Status -eq 201) "HTTP $($r.Status) $($r.Error)"
$token = if ($r.Json) { $r.Json.accessToken } else { "" }
$refresh = if ($r.Json) { $r.Json.refreshToken } else { "" }

$r = Invoke-Api "POST" "$ApiBase/auth/login" "" @{
    phoneNumber = $buyerPhone
    password    = $Password
}
Report "login buyer" ($r.Status -eq 200) "HTTP $($r.Status) $($r.Error)"
if ($r.Json) { $token = $r.Json.accessToken; $refresh = $r.Json.refreshToken }

if ($refresh) {
    $r = Invoke-Api "POST" "$ApiBase/auth/refresh" "" @{ refreshToken = $refresh }
    Report "refresh buyer token" ($r.Status -eq 200) "HTTP $($r.Status) $($r.Error)"
    if ($r.Json) { $token = $r.Json.accessToken; $refresh = $r.Json.refreshToken }
} else {
    Report "refresh buyer token" $false "no refresh token from register/login"
}

$r = Invoke-Api "GET" "$ApiBase/auth/me" $token
Report "get current user (buyer)" ($r.Status -eq 200) "HTTP $($r.Status) $($r.Error)"

$r = Invoke-Api "GET" "$ApiBase/properties?page=1&pageSize=6"
Report "list properties (public)" ($r.Status -eq 200) "HTTP $($r.Status) $($r.Error)"

$r = Invoke-Api "GET" "$ApiBase/game/round" $token
Report "get game round" ($r.Status -eq 200) "HTTP $($r.Status) $($r.Error) (needs at least one AVAILABLE property)"

if ($env:ADMIN_PHONE -and $env:ADMIN_PASSWORD) {
    $r = Invoke-Api "POST" "$ApiBase/auth/login" "" @{
        phoneNumber = $env:ADMIN_PHONE
        password    = $env:ADMIN_PASSWORD
    }
    Report "login admin" ($r.Status -eq 200) "HTTP $($r.Status) $($r.Error)"
    $adminToken = if ($r.Json) { $r.Json.accessToken } else { "" }
    $r = Invoke-Api "GET" "$ApiBase/admin/audit-logs?limit=10" $adminToken
    Report "admin lists audit logs" ($r.Status -eq 200) "HTTP $($r.Status) $($r.Error)"
} else {
    Write-Host "SKIP  admin steps (ADMIN_PHONE/ADMIN_PASSWORD not set)"
}

Write-Host ""
Write-Host "Summary: $script:Pass passed, $script:Fail failed"
Write-Host "For broker/property/favorite/inquiry/game-guess steps, run scripts/smoke-test.sh under Git Bash or WSL."
if ($script:Fail -gt 0) { exit 1 }
exit 0
