from __future__ import annotations

import asyncio

from fastapi import APIRouter, Request
from fastapi.responses import JSONResponse

router = APIRouter(tags=["health"])


@router.get("/healthz")
async def healthz() -> dict[str, str]:
    return {"status": "ok"}


@router.get("/readyz")
async def readyz(request: Request) -> JSONResponse:
    store = request.app.state.bus_store
    ok = await asyncio.to_thread(store.ping)
    if not ok:
        return JSONResponse(
            status_code=503,
            content={"status": "not_ready", "cassandra": "unreachable"},
        )
    return JSONResponse(
        status_code=200,
        content={"status": "ready", "cassandra": "ok"},
    )
