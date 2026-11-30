from __future__ import annotations

import asyncio
import json
import logging
from collections.abc import AsyncIterator

from fastapi import APIRouter, Request
from starlette.responses import StreamingResponse

from app.application import buses as use_cases
from app.domain.errors import StoreUnavailable

log = logging.getLogger(__name__)

router = APIRouter(prefix="/v1", tags=["stream"])

# Política MVP (SPEC-40-02): poll Cassandra cada SSE_POLL_INTERVAL_SEC (default 3s)
# y emitir un evento SSE `snapshot` con body buses.list.v1.
# Heartbeat (comentario SSE `:`) cada SSE_HEARTBEAT_SEC (default 10s, ≤15s).


@router.get("/stream/positions")
async def stream_positions(request: Request) -> StreamingResponse:
    settings = request.app.state.settings
    reader = request.app.state.bus_store
    poll = max(0.5, float(settings.sse_poll_interval_sec))
    heartbeat = max(1.0, float(settings.sse_heartbeat_sec))

    async def gen() -> AsyncIterator[bytes]:
        next_poll = 0.0
        next_hb = 0.0
        loop = asyncio.get_running_loop()
        while True:
            if await request.is_disconnected():
                break
            now = loop.time()
            try:
                if now >= next_poll:
                    listing = await asyncio.to_thread(use_cases.list_buses, reader)
                    payload = json.dumps(listing.to_contract(), separators=(",", ":"))
                    # Un evento = snapshot listado (documentado en README).
                    yield f"event: snapshot\ndata: {payload}\n\n".encode("utf-8")
                    next_poll = now + poll
                    next_hb = now + heartbeat
                elif now >= next_hb:
                    yield b": heartbeat\n\n"
                    next_hb = now + heartbeat
            except StoreUnavailable:
                log.warning("sse: cassandra unavailable; will retry")
                yield b": cassandra_unavailable\n\n"
                next_poll = now + poll
                next_hb = now + heartbeat
            except Exception:  # noqa: BLE001 — keep stream alive
                log.exception("sse: unexpected error")
                yield b": error\n\n"
                next_poll = now + poll
                next_hb = now + heartbeat

            sleep_for = min(next_poll, next_hb) - loop.time()
            await asyncio.sleep(max(0.05, sleep_for))

    headers = {
        "Cache-Control": "no-cache",
        "Connection": "keep-alive",
        "X-Accel-Buffering": "no",
    }
    return StreamingResponse(
        gen(),
        media_type="text/event-stream",
        headers=headers,
    )
