/**
 * Expo config — secrets vía env / EAS, nunca hardcodeados.
 * Vars: GO_INGEST_BASE_URL, BUS_ID, INGEST_TOKEN
 * Carga opcional de .env local (sin dependencia dotenv).
 */
const fs = require("fs");
const path = require("path");

function loadDotEnv() {
  const file = path.join(__dirname, ".env");
  if (!fs.existsSync(file)) return;
  for (const line of fs.readFileSync(file, "utf8").split(/\r?\n/)) {
    const trimmed = line.trim();
    if (!trimmed || trimmed.startsWith("#")) continue;
    const eq = trimmed.indexOf("=");
    if (eq <= 0) continue;
    const key = trimmed.slice(0, eq).trim();
    let val = trimmed.slice(eq + 1).trim();
    if (
      (val.startsWith('"') && val.endsWith('"')) ||
      (val.startsWith("'") && val.endsWith("'"))
    ) {
      val = val.slice(1, -1);
    }
    if (process.env[key] === undefined) process.env[key] = val;
  }
}

loadDotEnv();

module.exports = {
  expo: {
    name: "Fleet Driver",
    slug: "fleet-mobile",
    version: "0.1.0",
    orientation: "portrait",
    userInterfaceStyle: "light",
    platforms: ["ios", "android"],
    ios: {
      supportsTablet: false,
      bundleIdentifier: "local.fleet.driver",
    },
    android: {
      package: "local.fleet.driver",
    },
    extra: {
      goIngestBaseUrl:
        process.env.GO_INGEST_BASE_URL || "http://10.0.2.2:8080",
      busId: process.env.BUS_ID || "BUS-MOBILE-001",
      ingestToken: process.env.INGEST_TOKEN || "",
      pingIntervalMs: Number(process.env.PING_INTERVAL_MS || "3000"),
      eas: {
        projectId: process.env.EAS_PROJECT_ID || undefined,
      },
    },
  },
};
