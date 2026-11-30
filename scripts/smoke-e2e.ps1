#Requires -Version 5.1
<#
.SYNOPSIS
  Smoke E2E write-path: go-ingest health -> POST telemetry -> Cassandra + Postgres.

.DESCRIPTION
  Lee INGEST_TOKEN de .env (raiz del repo) sin echo del valor.
  Exit 0 si OK; nonzero si FAIL.

.NOTES
  Prerrequisito: compose con go-ingest, workers, cassandra, postgres healthy.
#>
$ErrorActionPreference = "Stop"

$RepoRoot = Split-Path -Parent $PSScriptRoot
if (-not (Test-Path (Join-Path $RepoRoot ".env.example"))) {
  Write-Error "No se encontro raiz del repo (.env.example) desde $RepoRoot"
  exit 2
}

function Write-Step([string]$msg) { Write-Host "==> $msg" -ForegroundColor Cyan }
function Write-Ok([string]$msg) { Write-Host "OK  $msg" -ForegroundColor Green }
function Write-Fail([string]$msg) { Write-Host "FAIL $msg" -ForegroundColor Red }

function Get-DotEnvValue([string]$key) {
  $envPath = Join-Path $RepoRoot ".env"
  if (-not (Test-Path $envPath)) {
    throw ".env no existe en $RepoRoot - copiar desde .env.example"
  }
  $line = Get-Content $envPath | Where-Object { $_ -match ("^\s*" + [regex]::Escape($key) + "\s*=") } | Select-Object -First 1
  if (-not $line) {
    throw "Variable $key no encontrada en .env"
  }
  $value = ($line -replace ("^\s*" + [regex]::Escape($key) + "\s*="), "").Trim()
  if ($value.StartsWith('"') -and $value.EndsWith('"')) {
    $value = $value.Substring(1, $value.Length - 2)
  }
  if ([string]::IsNullOrWhiteSpace($value)) {
    throw "$key esta vacio en .env"
  }
  return $value
}

$IngestBase = if ($env:GO_INGEST_BASE_URL) { $env:GO_INGEST_BASE_URL.TrimEnd("/") } else { "http://localhost:8080" }
$PgUser = if ($env:POSTGRES_USER) { $env:POSTGRES_USER } else { "fleet" }
$PgDb = if ($env:POSTGRES_DB) { $env:POSTGRES_DB } else { "fleet_analytics" }
$WaitSec = if ($env:SMOKE_WAIT_SEC) { [int]$env:SMOKE_WAIT_SEC } else { 8 }
$Retries = if ($env:SMOKE_RETRIES) { [int]$env:SMOKE_RETRIES } else { 6 }

$stamp = Get-Date -Format "yyyyMMddHHmmss"
$busId = "BUS-SMOKE-$stamp"
$idemKey = "${busId}:smoke-$stamp"
$ts = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ss.000Z")

$healthUrl = "${IngestBase}/healthz"
$telemetryUrl = "${IngestBase}/v1/telemetry"

Write-Step "1/4 Health go-ingest ($healthUrl)"
try {
  $health = Invoke-WebRequest -Uri $healthUrl -Method GET -UseBasicParsing -TimeoutSec 5
  if ($health.StatusCode -ne 200) {
    Write-Fail "healthz status $($health.StatusCode)"
    exit 1
  }
  Write-Ok "go-ingest healthy"
} catch {
  Write-Fail "go-ingest healthz: $($_.Exception.Message)"
  exit 1
}

Write-Step "2/4 POST /v1/telemetry (bus_id=$busId)"
try {
  $token = Get-DotEnvValue "INGEST_TOKEN"
} catch {
  Write-Fail $_.Exception.Message
  exit 2
}

$bodyObj = @{
  bus_id    = $busId
  ts        = $ts
  lat       = 4.711
  lon       = -74.0721
  idem_key  = $idemKey
  speed_kmh = 12.5
  source    = "k6"
}
$bodyJson = $bodyObj | ConvertTo-Json -Compress

try {
  $resp = Invoke-WebRequest -Uri $telemetryUrl -Method POST -UseBasicParsing -TimeoutSec 10 `
    -Headers @{ Authorization = "Bearer $token"; "Content-Type" = "application/json" } `
    -Body $bodyJson
  if ($resp.StatusCode -ne 202) {
    Write-Fail "telemetry status $($resp.StatusCode)"
    exit 1
  }
  Write-Ok "telemetry accepted (202)"
} catch {
  Write-Fail "POST telemetry: $($_.Exception.Message)"
  exit 1
}

Write-Step "3/4 Esperar workers (${WaitSec}s + hasta $Retries reintentos)"
Start-Sleep -Seconds $WaitSec

$cassOk = $false
$pgOk = $false

for ($i = 1; $i -le $Retries; $i++) {
  Write-Host "    intento $i/$Retries..."

  if (-not $cassOk) {
    $cql = "SELECT bus_id, last_idem_key FROM fleet_hot.bus_latest_position WHERE bus_id='$busId';"
    $cassOut = docker exec fleet-cassandra cqlsh -e $cql 2>&1 | Out-String
    if ($LASTEXITCODE -eq 0 -and $cassOut -match [regex]::Escape($busId) -and $cassOut -match [regex]::Escape($idemKey)) {
      $cassOk = $true
      Write-Ok "Cassandra fila bus_id + last_idem_key"
    }
  }

  if (-not $pgOk) {
    $sql = "SELECT bus_id, idem_key FROM telemetry_facts WHERE idem_key='$idemKey';"
    $pgOut = docker exec fleet-postgres psql -U $PgUser -d $PgDb -tAc $sql 2>&1 | Out-String
    if ($LASTEXITCODE -eq 0 -and $pgOut -match [regex]::Escape($busId)) {
      $pgOk = $true
      Write-Ok "Postgres fila idem_key"
    }
  }

  if ($cassOk -and $pgOk) { break }
  Start-Sleep -Seconds 3
}

Write-Step "4/4 Resultado"
if (-not $cassOk) {
  Write-Fail "sin fila Cassandra para $busId / $idemKey"
}
if (-not $pgOk) {
  Write-Fail "sin fila Postgres para idem_key=$idemKey"
}

if ($cassOk -and $pgOk) {
  Write-Ok "smoke E2E PASS (bus_id=$busId)"
  exit 0
}

Write-Fail "smoke E2E FAIL"
exit 1
