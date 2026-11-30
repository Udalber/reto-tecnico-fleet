from __future__ import annotations

import asyncio
import logging

from fastapi import APIRouter, Request
from fastapi.responses import JSONResponse
from pydantic import BaseModel, Field

from app.application import agent_query as use_case
from app.domain.errors import (
    AgentFailed,
    AgentMisconfigured,
    AgentRateLimited,
    AgentTimeout,
    StoreUnavailable,
)

log = logging.getLogger(__name__)

router = APIRouter(prefix="/v1", tags=["agent"])


class AgentQueryBody(BaseModel):
    question: str = Field(..., min_length=1, description="Pregunta en lenguaje natural")


@router.post("/agent/query")
async def agent_query(body: AgentQueryBody, request: Request) -> JSONResponse:
    """SPEC-40-03 — LangChain/Gemini + tools Cassandra HOT."""
    settings = request.app.state.settings
    agent = getattr(request.app.state, "fleet_agent", None)
    timeout = max(5.0, float(settings.agent_timeout_sec))

    try:
        result = await asyncio.wait_for(
            asyncio.to_thread(use_case.ask_fleet_agent, agent, body.question),
            timeout=timeout,
        )
    except TimeoutError:
        log.warning("agent query timed out after %.0fs", timeout)
        return JSONResponse(
            status_code=504,
            content={"error": "timeout", "detail": "agent timed out"},
        )
    except AgentMisconfigured as exc:
        return JSONResponse(
            status_code=503,
            content={"error": "agent_unavailable", "detail": str(exc)},
        )
    except AgentTimeout:
        return JSONResponse(
            status_code=504,
            content={"error": "timeout", "detail": "agent timed out"},
        )
    except StoreUnavailable as exc:
        log.warning("agent store unavailable: %s", exc)
        return JSONResponse(
            status_code=503,
            content={"error": "service_unavailable", "detail": "hot store unavailable"},
        )
    except AgentRateLimited:
        return JSONResponse(
            status_code=429,
            content={"error": "rate_limited", "detail": "LLM quota exceeded; retry later"},
        )
    except AgentFailed:
        return JSONResponse(
            status_code=502,
            content={"error": "agent_failed", "detail": "LLM or tool loop failed"},
        )

    return JSONResponse(status_code=200, content=result.to_contract())
