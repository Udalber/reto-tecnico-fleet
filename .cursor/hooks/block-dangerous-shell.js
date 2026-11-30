#!/usr/bin/env node
/**
 * beforeShellExecution — bloquea o pide confirmación para comandos destructivos.
 * fail-open si el JSON de entrada es inválido.
 */
const fs = require("fs");

function readStdin() {
  try {
    return fs.readFileSync(0, "utf8");
  } catch {
    return "";
  }
}

function out(obj) {
  process.stdout.write(JSON.stringify(obj));
}

const raw = readStdin();
let input = {};
try {
  input = JSON.parse(raw || "{}");
} catch {
  out({ permission: "allow" });
  process.exit(0);
}

const command = String(input.command || input.cmd || "").toLowerCase();

if (!command.trim()) {
  out({ permission: "allow" });
  process.exit(0);
}

// Deny hard
const denyPatterns = [
  /git\s+push\s+[^\n]*--force/,
  /git\s+push\s+-f\b/,
  /git\s+reset\s+--hard/,
  /git\s+clean\s+-fd/,
  /rm\s+(-[a-z]*f[a-z]*\s+)?\/\s*$/,
  /rm\s+-rf\s+[\/~]/,
  /Remove-Item\s+[^\n]*-Recurse[^\n]*-Force[^\n]*(\\|\/)Users/i,
  /docker\s+system\s+prune/,
  /docker\s+volume\s+prune/,
  /mkfs\./,
  /format\s+[a-z]:/i,
];

// Ask (human gate)
const askPatterns = [
  /\brm\s+-rf\b/,
  /Remove-Item\s+[^\n]*-Recurse/i,
  /git\s+checkout\s+--\s+\./,
  /drop\s+(keyspace|table|database)\b/,
  /truncate\s+table\b/,
  /kubectl\s+delete\b/,
  /terraform\s+destroy\b/,
  /\.env\b.*\b(rm|del|Remove-Item)\b/,
  /\b(rm|del|Remove-Item)\b[^\n]*\.env\b/,
];

for (const re of denyPatterns) {
  if (re.test(command)) {
    out({
      permission: "deny",
      user_message:
        "Hook bloqueó un comando destructivo (force push / reset hard / prune / wipe).",
      agent_message:
        "Comando denegado por block-dangerous-shell. Elige una alternativa segura o pide confirmación humana explícita fuera del hook.",
    });
    process.exit(0);
  }
}

for (const re of askPatterns) {
  if (re.test(command)) {
    out({
      permission: "ask",
      user_message:
        "Este comando puede ser destructivo. Revisa antes de continuar.",
      agent_message:
        "Hook block-dangerous-shell pide confirmación humana para este shell.",
    });
    process.exit(0);
  }
}

out({ permission: "allow" });
process.exit(0);
