#Requires -Version 5.1
<#
.SYNOPSIS
  Setup Metabase demo BI: admin (si hace falta), Postgres fleet_ro, 3 preguntas KPI, dashboard.

.DESCRIPTION
  Automatiza SPEC-10-05 acceptance (Metabase).
  - Si Metabase no tiene admin: POST /api/setup con setup-token.
  - Si ya hay admin: login con METABASE_ADMIN_* de .env.
  - Conecta DB fleet_analytics via host Compose postgres con user RO.
  - Crea preguntas nativas sobre kpi_* y dashboard "Fleet BI MVP".
  Nunca imprime passwords.

.NOTES
  Prerrequisito: compose con metabase + postgres healthy y vistas KPI creadas.
  Uso: .\scripts\metabase-setup.ps1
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
function Write-Warn([string]$msg) { Write-Host "WARN $msg" -ForegroundColor Yellow }

function Get-DotEnvValue([string]$key, [string]$default = $null) {
  $envPath = Join-Path $RepoRoot ".env"
  if (Test-Path $envPath) {
    $line = Get-Content $envPath | Where-Object { $_ -match ("^\s*" + [regex]::Escape($key) + "\s*=") } | Select-Object -First 1
    if ($line) {
      $value = ($line -replace ("^\s*" + [regex]::Escape($key) + "\s*="), "").Trim()
      if ($value.StartsWith('"') -and $value.EndsWith('"')) {
        $value = $value.Substring(1, $value.Length - 2)
      }
      if (-not [string]::IsNullOrWhiteSpace($value)) { return $value }
    }
  }
  $fromEnv = [Environment]::GetEnvironmentVariable($key)
  if (-not [string]::IsNullOrWhiteSpace($fromEnv)) { return $fromEnv }
  return $default
}

function Invoke-MbJson {
  param(
    [Parameter(Mandatory)] [string]$Method,
    [Parameter(Mandatory)] [string]$Url,
    [hashtable]$Headers = @{},
    [object]$Body = $null,
    [int[]]$OkStatuses = @(200, 201, 202)
  )
  $params = @{
    Uri             = $Url
    Method          = $Method
    Headers         = $Headers
    UseBasicParsing = $true
    TimeoutSec      = 60
  }
  if ($null -ne $Body) {
    $params.ContentType = "application/json; charset=utf-8"
    $params.Body = ($Body | ConvertTo-Json -Depth 12 -Compress)
  }
  try {
    $resp = Invoke-WebRequest @params
  } catch {
    $ex = $_.Exception
    $status = $null
    $raw = $null
    if ($ex.Response) {
      $status = [int]$ex.Response.StatusCode
      try {
        $reader = New-Object System.IO.StreamReader($ex.Response.GetResponseStream())
        $raw = $reader.ReadToEnd()
        $reader.Close()
      } catch { }
    }
    throw "HTTP $Method $Url fallo (status=$status): $raw"
  }
  if ($OkStatuses -notcontains [int]$resp.StatusCode) {
    throw "HTTP $Method $Url status inesperado $($resp.StatusCode): $($resp.Content)"
  }
  if ([string]::IsNullOrWhiteSpace($resp.Content)) { return $null }
  return ($resp.Content | ConvertFrom-Json)
}

function Get-ReadonlyPgCreds {
  # Prefer FLEET_PG_READONLY_URL; fallback METABASE_PG_* / defaults del init SQL.
  $url = Get-DotEnvValue "FLEET_PG_READONLY_URL"
  $user = Get-DotEnvValue "METABASE_PG_USER" "fleet_ro"
  $pass = Get-DotEnvValue "METABASE_PG_PASSWORD"
  $db = Get-DotEnvValue "POSTGRES_DB" "fleet_analytics"

  if ($url -match 'postgresql://([^:]+):([^@]+)@') {
    $user = $Matches[1]
    $pass = $Matches[2]
  }
  if ([string]::IsNullOrWhiteSpace($pass)) {
    $pass = "fleet_ro"  # password del init 01-fleet-ro.sql (solo demo local)
  }
  return @{ User = $user; Password = $pass; Db = $db }
}

# --- config ---
$MbBase = (Get-DotEnvValue "METABASE_URL" "http://localhost:3000").TrimEnd("/")
$AdminEmail = Get-DotEnvValue "METABASE_ADMIN_EMAIL" "admin@fleet.local"
$AdminPassword = Get-DotEnvValue "METABASE_ADMIN_PASSWORD" "FleetAdmin1!"
$AdminFirst = Get-DotEnvValue "METABASE_ADMIN_FIRST_NAME" "Fleet"
$AdminLast = Get-DotEnvValue "METABASE_ADMIN_LAST_NAME" "Admin"
$SiteName = Get-DotEnvValue "METABASE_SITE_NAME" "Fleet Demo"
$DbDisplayName = "Fleet Analytics"
$DashName = "Fleet BI MVP"
$PgContainer = Get-DotEnvValue "POSTGRES_CONTAINER" "fleet-postgres"
$PgAppUser = Get-DotEnvValue "POSTGRES_USER" "fleet"
$Ro = Get-ReadonlyPgCreds
# Host visto desde el contenedor Metabase (Compose network)
$PgHost = Get-DotEnvValue "METABASE_PG_HOST" "postgres"
$PgPort = [int](Get-DotEnvValue "METABASE_PG_PORT" "5432")

$SessionHeaders = @{}

# --- 1) health ---
Write-Step "1/6 Health Metabase ($MbBase)"
try {
  $health = Invoke-MbJson -Method GET -Url "$MbBase/api/health"
  if ($health.status -ne "ok") { throw "status=$($health.status)" }
  Write-Ok "Metabase healthy"
} catch {
  Write-Fail "Metabase no responde en $MbBase - levantar compose primero"
  throw
}

# --- 2) SQL verify vistas ---
Write-Step "2/6 Verificar vistas KPI en Postgres"
$verifySql = "SELECT 'kpi_pings_by_source' AS v, COUNT(*)::text AS n FROM kpi_pings_by_source UNION ALL SELECT 'kpi_avg_speed_by_hour', COUNT(*)::text FROM kpi_avg_speed_by_hour UNION ALL SELECT 'kpi_buses_inactive_15m', COUNT(*)::text FROM kpi_buses_inactive_15m;"
try {
  $out = & docker exec $PgContainer psql -U $PgAppUser -d $Ro.Db -t -A -F "," -c $verifySql
  if ($LASTEXITCODE -ne 0) { throw "psql exit $LASTEXITCODE" }
  Write-Host $out
  Write-Ok "Vistas KPI consultables"
} catch {
  Write-Fail "No se pudieron consultar vistas KPI ($PgContainer / $($Ro.Db))"
  throw
}

# --- 3) setup o login ---
Write-Step "3/6 Admin session"
$props = Invoke-MbJson -Method GET -Url "$MbBase/api/session/properties"
$sessionId = $null

if (-not $props.'has-user-setup') {
  $token = $props.'setup-token'
  if ([string]::IsNullOrWhiteSpace($token)) {
    throw "has-user-setup=false pero no hay setup-token"
  }
  Write-Warn "Primer arranque: creando admin via /api/setup (email=$AdminEmail)"
  $setupBody = @{
    token = $token
    user  = @{
      email      = $AdminEmail
      password   = $AdminPassword
      first_name = $AdminFirst
      last_name  = $AdminLast
    }
    prefs = @{
      site_name   = $SiteName
      site_locale = "es"
    }
  }
  $setupResp = Invoke-MbJson -Method POST -Url "$MbBase/api/setup" -Body $setupBody
  $sessionId = $setupResp.id
  if ([string]::IsNullOrWhiteSpace($sessionId)) {
    throw "Setup OK pero sin session id en respuesta"
  }
  Write-Ok "Admin creado + session"
} else {
  Write-Step "Login con METABASE_ADMIN_EMAIL"
  $login = Invoke-MbJson -Method POST -Url "$MbBase/api/session" -Body @{
    username = $AdminEmail
    password = $AdminPassword
  }
  $sessionId = $login.id
  if ([string]::IsNullOrWhiteSpace($sessionId)) {
    throw "Login fallo - revisar METABASE_ADMIN_EMAIL / METABASE_ADMIN_PASSWORD en .env"
  }
  Write-Ok "Session OK"
}

$SessionHeaders = @{ "X-Metabase-Session" = $sessionId }

# --- 4) database ---
Write-Step "4/6 Database Postgres (user RO)"
$dbs = Invoke-MbJson -Method GET -Url "$MbBase/api/database" -Headers $SessionHeaders
$dbId = $null
$data = $dbs.data
if (-not $data) { $data = @($dbs) }
foreach ($d in @($data)) {
  if ($d.name -eq $DbDisplayName -and $d.engine -eq "postgres") {
    $dbId = [int]$d.id
    break
  }
}

if ($dbId) {
  Write-Ok "DB ya existe id=$dbId"
} else {
  $dbBody = @{
    name         = $DbDisplayName
    engine       = "postgres"
    is_full_sync = $true
    is_on_demand = $false
    details      = @{
      host                  = $PgHost
      port                  = $PgPort
      dbname                = $Ro.Db
      user                  = $Ro.User
      password              = $Ro.Password
      ssl                   = $false
      "tunnel-enabled"      = $false
      "schema-filters-type" = "all"
    }
  }
  $created = Invoke-MbJson -Method POST -Url "$MbBase/api/database" -Headers $SessionHeaders -Body $dbBody
  $dbId = [int]$created.id
  Write-Ok "DB creada id=$dbId (host=$PgHost db=$($Ro.Db) user=$($Ro.User))"
  try {
    Invoke-MbJson -Method POST -Url "$MbBase/api/database/$dbId/sync_schema" -Headers $SessionHeaders | Out-Null
  } catch {
    Write-Warn "sync_schema omitido: $_"
  }
}

# --- 5) questions ---
Write-Step "5/6 Preguntas KPI (native SQL)"
$questions = @(
  @{
    Name        = "KPI - Pings por source"
    Description = "Volumen por source (mobile / montecarlo / k6)"
    Display     = "bar"
    Sql         = "SELECT source, ping_count, buses FROM kpi_pings_by_source ORDER BY ping_count DESC;"
    Viz         = @{ "graph.dimensions" = @("source"); "graph.metrics" = @("ping_count") }
  },
  @{
    Name        = "KPI - Avg speed by hour"
    Description = "Velocidad promedio y ping_count por bucket horario"
    Display     = "line"
    Sql         = "SELECT hour_bucket, avg_speed_kmh, ping_count FROM kpi_avg_speed_by_hour ORDER BY hour_bucket DESC LIMIT 48;"
    Viz         = @{ "graph.dimensions" = @("hour_bucket"); "graph.metrics" = @("avg_speed_kmh") }
  },
  @{
    Name        = "KPI - Buses inactivos > 15m"
    Description = "Buses cuya ultima telemetria es > 15 minutos"
    Display     = "table"
    Sql         = "SELECT bus_id, last_ts FROM kpi_buses_inactive_15m ORDER BY last_ts ASC LIMIT 200;"
    Viz         = @{}
  }
)

$existingCards = Invoke-MbJson -Method GET -Url "$MbBase/api/card" -Headers $SessionHeaders
$cardByName = @{}
foreach ($c in @($existingCards)) {
  if ($c.name) { $cardByName[$c.name] = [int]$c.id }
}

$cardIds = @()
foreach ($q in $questions) {
  if ($cardByName.ContainsKey($q.Name)) {
    $cid = $cardByName[$q.Name]
    Write-Ok "Pregunta ya existe: $($q.Name) id=$cid"
    $cardIds += $cid
    continue
  }
  $cardBody = @{
    name                   = $q.Name
    description            = $q.Description
    display                = $q.Display
    visualization_settings = $q.Viz
    dataset_query          = @{
      type     = "native"
      native   = @{
        query           = $q.Sql
        "template-tags" = @{}
      }
      database = $dbId
    }
  }
  $card = Invoke-MbJson -Method POST -Url "$MbBase/api/card" -Headers $SessionHeaders -Body $cardBody
  $cid = [int]$card.id
  Write-Ok "Pregunta creada: $($q.Name) id=$cid"
  $cardIds += $cid
}

Write-Step "Probar query de la 1ra pregunta (gate SPEC-10-05 #3)"
try {
  $qResult = Invoke-MbJson -Method POST -Url "$MbBase/api/card/$($cardIds[0])/query" -Headers $SessionHeaders -Body @{}
  $rowCount = 0
  if ($qResult.data -and $qResult.data.rows) { $rowCount = @($qResult.data.rows).Count }
  Write-Ok "Query OK ($rowCount filas) - permisos RO OK"
} catch {
  Write-Fail "Query RO de aceptacion fallo (card id=$($cardIds[0])): $_"
  exit 1
}

# --- 6) dashboard ---
Write-Step "6/6 Dashboard '$DashName'"
$dashboards = Invoke-MbJson -Method GET -Url "$MbBase/api/dashboard" -Headers $SessionHeaders
$dashId = $null
foreach ($d in @($dashboards)) {
  if ($d.name -eq $DashName) { $dashId = [int]$d.id; break }
}

if (-not $dashId) {
  $dash = Invoke-MbJson -Method POST -Url "$MbBase/api/dashboard" -Headers $SessionHeaders -Body @{
    name        = $DashName
    description = "KPIs analiticos MVP (SPEC-10-05). No es mapa RT."
  }
  $dashId = [int]$dash.id
  Write-Ok "Dashboard creado id=$dashId"
} else {
  Write-Ok "Dashboard ya existe id=$dashId"
}

$dashDetail = Invoke-MbJson -Method GET -Url "$MbBase/api/dashboard/$dashId" -Headers $SessionHeaders
$existingDashCardIds = @()
if ($dashDetail.dashcards) {
  foreach ($dc in @($dashDetail.dashcards)) {
    if ($dc.card_id) { $existingDashCardIds += [int]$dc.card_id }
  }
}

$layouts = @(
  @{ size_x = 8; size_y = 6; row = 0; col = 0 },
  @{ size_x = 10; size_y = 6; row = 0; col = 8 },
  @{ size_x = 18; size_y = 6; row = 6; col = 0 }
)

$needPut = $false
$newDashcards = @()
$neg = -1
if ($dashDetail.dashcards) {
  foreach ($dc in @($dashDetail.dashcards)) {
    $newDashcards += @{
      id                     = [int]$dc.id
      card_id                = $dc.card_id
      row                    = [int]$dc.row
      col                    = [int]$dc.col
      size_x                 = [int]$dc.size_x
      size_y                 = [int]$dc.size_y
      parameter_mappings     = @()
      visualization_settings = @{}
    }
  }
}

for ($i = 0; $i -lt $cardIds.Count; $i++) {
  $cid = $cardIds[$i]
  if ($existingDashCardIds -contains $cid) { continue }
  $lay = $layouts[$i]
  $newDashcards += @{
    id                     = $neg
    card_id                = $cid
    row                    = $lay.row
    col                    = $lay.col
    size_x                 = $lay.size_x
    size_y                 = $lay.size_y
    parameter_mappings     = @()
    visualization_settings = @{}
  }
  $neg--
  $needPut = $true
}

if ($needPut) {
  $putBody = @{
    name        = $DashName
    description = "KPIs analiticos MVP (SPEC-10-05). No es mapa RT."
    dashcards   = $newDashcards
    parameters  = @()
  }
  if ($null -ne $dashDetail.collection_id) {
    $putBody.collection_id = $dashDetail.collection_id
  }
  Invoke-MbJson -Method PUT -Url "$MbBase/api/dashboard/$dashId" -Headers $SessionHeaders -Body $putBody | Out-Null
  Write-Ok "Dashcards actualizados"
} else {
  Write-Ok "Dashboard ya tiene las 3 preguntas"
}

Write-Host ""
Write-Ok "Listo"
Write-Host "  UI:          $MbBase"
Write-Host "  Dashboard:   $MbBase/dashboard/$dashId-fleet-bi-mvp"
Write-Host "  Preguntas:   $MbBase/collection/root"
Write-Host "  Login email: $AdminEmail"
Write-Host "  (password en .env -> METABASE_ADMIN_PASSWORD; no se imprime)"
exit 0
