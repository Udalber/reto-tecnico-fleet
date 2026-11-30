"""Consultas de flota usadas por tools del agente (solo lectura HOT)."""

from __future__ import annotations

import json
from datetime import datetime, timezone

from app.domain.models import bus_brief, bus_to_agent_state
from app.domain.ports import BusPositionReader

_DEFAULT_STOPPED_MIN = 20.0


def get_bus_state_json(reader: BusPositionReader, bus_id: str) -> str:
    """agent.tool.bus_state.v1 o mensaje honesto si no existe."""
    pos = reader.get_by_id(bus_id.strip())
    if pos is None:
        return json.dumps(
            {"found": False, "bus_id": bus_id, "message": "bus not found in HOT store"},
            ensure_ascii=False,
        )
    return json.dumps(
        {"found": True, "state": bus_to_agent_state(pos)},
        ensure_ascii=False,
    )


def list_stopped_buses_json(
    reader: BusPositionReader,
    min_minutes: float = _DEFAULT_STOPPED_MIN,
) -> str:
    """Buses stopped con stopped_minutes >= min_minutes."""
    now = datetime.now(timezone.utc)
    threshold = max(0.0, float(min_minutes))
    matched: list[dict] = []
    for pos in reader.list_all():
        if pos.motion_status != "stopped":
            continue
        state = bus_to_agent_state(pos, now=now)
        minutes = state.get("stopped_minutes")
        if minutes is None:
            # stopped sin stopped_since: no podemos afirmar duración → excluir
            continue
        if float(minutes) >= threshold:
            matched.append(state)
    matched.sort(key=lambda s: float(s.get("stopped_minutes") or 0), reverse=True)
    return json.dumps(
        {
            "min_minutes": threshold,
            "count": len(matched),
            "buses": matched,
        },
        ensure_ascii=False,
    )


def list_buses_json(
    reader: BusPositionReader,
    motion_status: str | None = None,
    route_id: str | None = None,
) -> str:
    """Listado breve; filtros opcionales por motion_status / route_id."""
    status_filter = motion_status.strip().lower() if motion_status else None
    route_filter = route_id.strip() if route_id else None
    if status_filter and status_filter not in ("moving", "stopped", "unknown"):
        return json.dumps(
            {
                "error": "invalid_motion_status",
                "allowed": ["moving", "stopped", "unknown"],
            },
            ensure_ascii=False,
        )
    out: list[dict] = []
    for pos in reader.list_all():
        if status_filter and pos.motion_status != status_filter:
            continue
        if route_filter and (pos.route_id or "") != route_filter:
            continue
        out.append(bus_brief(pos))
    return json.dumps({"count": len(out), "buses": out}, ensure_ascii=False)
