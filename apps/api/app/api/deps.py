from __future__ import annotations

from typing import Annotated

from fastapi import Request

from app.domain.ports import BusPositionReader
from app.infrastructure.config import Settings


def get_settings(request: Request) -> Settings:
    return request.app.state.settings  # type: ignore[no-any-return]


def get_bus_reader(request: Request) -> BusPositionReader:
    return request.app.state.bus_store  # type: ignore[no-any-return]


SettingsDep = Annotated[Settings, ...]
ReaderDep = Annotated[BusPositionReader, ...]
