from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone
from typing import Literal

MotionStatus = Literal["moving", "stopped", "unknown"]


@dataclass(frozen=True, slots=True)
class BusPosition:
    """Shape alineado a buses.position.v1 (SPEC-10-03)."""

    bus_id: str
    lat: float
    lon: float
    updated_at: datetime
    motion_status: MotionStatus
    speed_kmh: float | None = None
    heading_deg: float | None = None
    stopped_since: datetime | None = None
    route_id: str | None = None

    def to_contract(self) -> dict:
        return {
            "bus_id": self.bus_id,
            "lat": self.lat,
            "lon": self.lon,
            "speed_kmh": self.speed_kmh,
            "heading_deg": self.heading_deg,
            "updated_at": _iso(self.updated_at),
            "motion_status": self.motion_status,
            "stopped_since": _iso(self.stopped_since) if self.stopped_since else None,
            "route_id": self.route_id,
        }


@dataclass(frozen=True, slots=True)
class BusList:
    """Shape alineado a buses.list.v1."""

    generated_at: datetime
    buses: tuple[BusPosition, ...]

    def to_contract(self) -> dict:
        return {
            "generated_at": _iso(self.generated_at),
            "buses": [b.to_contract() for b in self.buses],
        }


@dataclass(frozen=True, slots=True)
class ToolTrace:
    """Traza opcional de una invocación de tool (demo/auditoría)."""

    tool: str
    args: dict
    ok: bool
    detail: str | None = None

    def to_contract(self) -> dict:
        out: dict = {"tool": self.tool, "args": self.args, "ok": self.ok}
        if self.detail is not None:
            out["detail"] = self.detail
        return out


@dataclass(frozen=True, slots=True)
class AgentAnswer:
    """Respuesta de POST /v1/agent/query."""

    answer: str
    tool_traces: tuple[ToolTrace, ...] = ()

    def to_contract(self) -> dict:
        body: dict = {"answer": self.answer}
        if self.tool_traces:
            body["tool_traces"] = [t.to_contract() for t in self.tool_traces]
        return body


def bus_to_agent_state(
    pos: BusPosition,
    *,
    now: datetime | None = None,
) -> dict:
    """Shape agent.tool.bus_state.v1 (tools LangChain → Cassandra HOT)."""
    ref = now or datetime.now(timezone.utc)
    stopped_minutes: float | None = None
    if pos.stopped_since is not None:
        delta = ref - pos.stopped_since
        stopped_minutes = max(0.0, delta.total_seconds() / 60.0)
    return {
        "bus_id": pos.bus_id,
        "lat": pos.lat,
        "lon": pos.lon,
        "speed_kmh": pos.speed_kmh,
        "updated_at": _iso(pos.updated_at),
        "motion_status": pos.motion_status,
        "stopped_since": _iso(pos.stopped_since) if pos.stopped_since else None,
        "stopped_minutes": stopped_minutes,
        "route_id": pos.route_id,
    }


def bus_brief(pos: BusPosition) -> dict:
    """Listado breve para tool list_buses."""
    return {
        "bus_id": pos.bus_id,
        "motion_status": pos.motion_status,
        "lat": pos.lat,
        "lon": pos.lon,
        "updated_at": _iso(pos.updated_at),
        "route_id": pos.route_id,
    }


def _iso(dt: datetime) -> str:
    if dt.tzinfo is None:
        return dt.isoformat(timespec="milliseconds") + "Z"
    return dt.isoformat(timespec="milliseconds").replace("+00:00", "Z")
