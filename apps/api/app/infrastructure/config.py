from __future__ import annotations

import os
from dataclasses import dataclass


def _split_origins(raw: str) -> list[str]:
    return [o.strip() for o in raw.split(",") if o.strip()]


def _first_env(*names: str) -> str | None:
    for name in names:
        val = os.getenv(name, "").strip()
        if val:
            return val
    return None


@dataclass(frozen=True, slots=True)
class Settings:
    cassandra_contact_points: tuple[str, ...]
    cassandra_port: int
    cassandra_keyspace: str
    cassandra_timeout_sec: float
    cors_origins: tuple[str, ...]
    sse_poll_interval_sec: float
    sse_heartbeat_sec: float
    api_read_token: str | None
    llm_provider: str
    llm_model: str
    google_api_key: str | None
    agent_timeout_sec: float
    llm_temperature: float


def load_settings() -> Settings:
    points = os.getenv("CASSANDRA_CONTACT_POINTS", "127.0.0.1")
    hosts = tuple(p.strip() for p in points.split(",") if p.strip())
    cors = _split_origins(
        os.getenv("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")
    )
    token = os.getenv("API_READ_TOKEN", "").strip() or None
    return Settings(
        cassandra_contact_points=hosts or ("127.0.0.1",),
        cassandra_port=int(os.getenv("CASSANDRA_PORT", "9042")),
        cassandra_keyspace=os.getenv("CASSANDRA_KEYSPACE", "fleet_hot"),
        cassandra_timeout_sec=float(os.getenv("CASSANDRA_TIMEOUT_SEC", "5")),
        cors_origins=tuple(cors),
        sse_poll_interval_sec=float(os.getenv("SSE_POLL_INTERVAL_SEC", "3")),
        sse_heartbeat_sec=float(os.getenv("SSE_HEARTBEAT_SEC", "10")),
        api_read_token=token,
        llm_provider=os.getenv("LLM_PROVIDER", "gemini").strip().lower() or "gemini",
        llm_model=os.getenv("LLM_MODEL", "gemini-3.5-flash").strip() or "gemini-3.5-flash",
        google_api_key=_first_env("GOOGLE_API_KEY", "GEMINI_API_KEY"),
        agent_timeout_sec=float(os.getenv("AGENT_TIMEOUT_SEC", "90")),
        llm_temperature=float(os.getenv("LLM_TEMPERATURE", "0.2")),
    )
