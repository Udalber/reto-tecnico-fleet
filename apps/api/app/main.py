from __future__ import annotations

import logging
from contextlib import asynccontextmanager
from collections.abc import AsyncIterator

from fastapi import FastAPI, Request
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import JSONResponse

from app.api.routers import agent, buses, health, stream
from app.domain.errors import BusNotFound, StoreUnavailable
from app.infrastructure.cassandra_store import CassandraBusStore
from app.infrastructure.config import load_settings
from app.infrastructure.gemini_agent import try_build_agent

logging.basicConfig(level=logging.INFO, format="%(levelname)s %(name)s %(message)s")
log = logging.getLogger("fleet.api")
# Evitar ruido HTTP del client Gemini (URLs sin secretos, pero verboso).
logging.getLogger("httpx").setLevel(logging.WARNING)
logging.getLogger("httpx2").setLevel(logging.WARNING)


@asynccontextmanager
async def lifespan(app: FastAPI) -> AsyncIterator[None]:
    settings = load_settings()
    store = CassandraBusStore(
        contact_points=settings.cassandra_contact_points,
        port=settings.cassandra_port,
        keyspace=settings.cassandra_keyspace,
        timeout_sec=settings.cassandra_timeout_sec,
    )
    try:
        store.connect()
        log.info(
            "cassandra connected hosts=%s keyspace=%s",
            settings.cassandra_contact_points,
            settings.cassandra_keyspace,
        )
    except StoreUnavailable as exc:
        # Arrancar igual: /healthz ok, /readyz 503, lecturas 503.
        log.error("cassandra connect deferred: %s", exc)
    app.state.settings = settings
    app.state.bus_store = store
    app.state.fleet_agent = try_build_agent(store, settings)
    yield
    store.close()


def create_app() -> FastAPI:
    settings = load_settings()
    app = FastAPI(
        title="Fleet Read API",
        version="0.2.0",
        description=(
            "Lectura operativa Cassandra HOT + agente LangChain/Gemini (PRD-40). "
            "Sin escritura de telemetría."
        ),
        lifespan=lifespan,
    )

    app.add_middleware(
        CORSMiddleware,
        allow_origins=list(settings.cors_origins),
        allow_credentials=True,
        allow_methods=["GET", "POST", "OPTIONS"],
        allow_headers=["*"],
    )

    @app.exception_handler(BusNotFound)
    async def _not_found(_request: Request, exc: BusNotFound) -> JSONResponse:
        return JSONResponse(
            status_code=404,
            content={"error": "not_found", "bus_id": exc.bus_id},
        )

    @app.exception_handler(StoreUnavailable)
    async def _store_down(_request: Request, exc: StoreUnavailable) -> JSONResponse:
        log.warning("store unavailable: %s", exc)
        return JSONResponse(
            status_code=503,
            content={"error": "service_unavailable", "detail": "hot store unavailable"},
        )

    app.include_router(health.router)
    app.include_router(buses.router)
    app.include_router(stream.router)
    app.include_router(agent.router)
    return app


app = create_app()
