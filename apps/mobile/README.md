# apps/mobile — React Native / Expo (PRD-60)

Cliente conductor: ping ~3 s de telemetría **solo hacia Go ingest** (`POST /v1/telemetry`, `source=mobile`). No Kafka, no FastAPI, no Cassandra.

## Layout

```text
apps/mobile/
  App.tsx                 # UI estados idle/sending/ok/queued/error
  src/config/             # GO_INGEST_BASE_URL, BUS_ID, token
  src/telemetry/          # event v1, HTTP client, loop ~3s
  src/offline/            # cola + drain
  .env.example
  README.md
```

## Setup

```powershell
cd apps/mobile
Copy-Item .env.example .env
# editar GO_INGEST_BASE_URL, BUS_ID, INGEST_TOKEN
npm install
# cargar env en la shell antes de Expo (app.config.js las lee):
Get-Content .env | ForEach-Object {
  if ($_ -match '^\s*#' -or $_ -notmatch '=') { return }
  $k,$v = $_.Split('=',2); Set-Item -Path "env:$k" -Value $v
}
npx expo start
```

- Emulador Android → host: `http://10.0.2.2:8080`
- iOS Simulator / device en LAN → `http://<IP-de-tu-PC>:8080`
- Prerrequisito: `go-ingest` up + `INGEST_TOKEN` válido

## Offline (SPEC-60-02)

| Store MVP | AsyncStorage JSON (`fleet.offline.queue.v1`) |
|-----------|-----------------------------------------------|
| Cap | **1000** eventos; overflow = **drop oldest** + `console.warn` |
| Drain | FIFO, 1 en vuelo; no regenera `idem_key` |
| 401 | Para drain; UI `error`; cola intacta |
| 400 | Marca `failed` (no reencolar) |
| 5xx / red | Reencola `pending` |

Toggle **Simular offline** en la UI para demo sin modo avión.

SQLite (`expo-sqlite`) queda como upgrade natural (mismo contrato de cola); AsyncStorage evita deps nativas pesadas en el scaffold.

## GPS

MVP stub: coords mock (Bogotá + ruido). Sin GPS real; background = fuera de alcance (foreground-only).

## CI

GitHub Actions: `.github/workflows/mobile-ci.yml` — job `typecheck` (`npm ci` + `npm run typecheck`).

## Seguridad

- `INGEST_TOKEN` solo `.env` / EAS Secrets; `.env` en `.gitignore`
- No loguear lat/lon en loop a nivel info
