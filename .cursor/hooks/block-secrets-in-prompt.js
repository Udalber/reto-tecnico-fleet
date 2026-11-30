#!/usr/bin/env node
/**
 * beforeSubmitPrompt — detecta secretos típicos en el prompt del usuario.
 * fail-open si no se puede parsear la entrada.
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
  out({ continue: true, permission: "allow" });
  process.exit(0);
}

const text = String(
  input.prompt ||
    input.text ||
    input.content ||
    input.message ||
    input.user_prompt ||
    ""
);

const patterns = [
  {
    name: "AWS Access Key",
    re: /\bAKIA[0-9A-Z]{16}\b/,
  },
  {
    name: "PEM private key",
    re: /-----BEGIN (RSA |EC |OPENSSH )?PRIVATE KEY-----/,
  },
  {
    name: "GitHub PAT",
    re: /\bghp_[A-Za-z0-9]{36,}\b/,
  },
  {
    name: "GitHub fine-grained/oauth",
    re: /\bgithub_pat_[A-Za-z0-9_]{20,}\b/,
  },
  {
    name: "OpenAI-like key",
    re: /\bsk-[A-Za-z0-9]{20,}\b/,
  },
  {
    name: "Slack token",
    re: /\bxox[baprs]-[A-Za-z0-9-]{10,}\b/,
  },
  {
    name: "Generic secret assignment",
    re: /\b(api[_-]?key|secret[_-]?key|password|passwd|client_secret)\s*=\s*['\"][^'\"]{12,}['\"]/i,
  },
];

const hits = [];
for (const p of patterns) {
  if (p.re.test(text)) hits.push(p.name);
}

if (hits.length > 0) {
  out({
    continue: false,
    permission: "deny",
    user_message: `Hook bloqueó el prompt: posible secreto detectado (${hits.join(", ")}). Quita credenciales y usa .env / secret manager.`,
    agent_message:
      "beforeSubmitPrompt: no enviar secretos al modelo. Pide al usuario redactar el prompt sin credenciales.",
  });
  process.exit(0);
}

out({ continue: true, permission: "allow" });
process.exit(0);
