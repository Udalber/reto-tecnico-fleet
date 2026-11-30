from __future__ import annotations

import asyncio

from fastapi import APIRouter, Request

from app.application import buses as use_cases

router = APIRouter(prefix="/v1", tags=["buses"])


@router.get("/buses")
async def list_buses(request: Request) -> dict:
    reader = request.app.state.bus_store
    result = await asyncio.to_thread(use_cases.list_buses, reader)
    return result.to_contract()


@router.get("/buses/{bus_id}")
async def get_bus(bus_id: str, request: Request) -> dict:
    reader = request.app.state.bus_store
    result = await asyncio.to_thread(use_cases.get_bus, reader, bus_id)
    return result.to_contract()
