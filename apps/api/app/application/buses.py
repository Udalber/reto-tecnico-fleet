from __future__ import annotations

from datetime import datetime, timezone

from app.domain.errors import BusNotFound
from app.domain.models import BusList, BusPosition
from app.domain.ports import BusPositionReader


def list_buses(reader: BusPositionReader) -> BusList:
    buses = reader.list_all()
    return BusList(
        generated_at=datetime.now(timezone.utc),
        buses=tuple(buses),
    )


def get_bus(reader: BusPositionReader, bus_id: str) -> BusPosition:
    pos = reader.get_by_id(bus_id)
    if pos is None:
        raise BusNotFound(bus_id)
    return pos
