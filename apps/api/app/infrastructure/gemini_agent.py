"""FleetAgent con ChatGoogleGenerativeAI (Gemini) + tool loop manual.

Se evita create_react_agent porque Gemini 3 exige thought_signature en
functionCall; el loop manual reenvía el AIMessage intacto (additional_kwargs).
"""

from __future__ import annotations

import logging
from typing import Any

from langchain_core.messages import AIMessage, BaseMessage, HumanMessage, SystemMessage, ToolMessage
from langchain_core.tools import BaseTool
from langchain_google_genai import ChatGoogleGenerativeAI

from app.domain.errors import (
    AgentFailed,
    AgentMisconfigured,
    AgentRateLimited,
    AgentTimeout,
    StoreUnavailable,
)
from app.domain.models import AgentAnswer, ToolTrace
from app.domain.ports import BusPositionReader
from app.infrastructure.agent_tools import build_hot_tools
from app.infrastructure.config import Settings

log = logging.getLogger(__name__)

_SYSTEM = """Eres el asistente de flota de buses en tiempo real.
Responde siempre en español, de forma breve y factual.
Solo puedes basarte en datos devueltos por las tools (Cassandra HOT).
Reglas:
- Nunca inventes bus_id, coordenadas ni estados que las tools no hayan devuelto.
- Si un bus no existe o no hay detenidos, dilo con claridad.
- No menciones Kafka, Postgres, Metabase ni escritura de telemetría.
- Usa get_bus_state, list_stopped_buses y/o list_buses según la pregunta.
"""

_MAX_STEPS = 8


class GeminiFleetAgent:
    """Implementación FleetAgent — tools solo lectura HOT."""

    def __init__(self, reader: BusPositionReader, settings: Settings) -> None:
        if settings.llm_provider not in ("gemini", "google", "google_genai"):
            raise AgentMisconfigured(
                f"unsupported LLM_PROVIDER={settings.llm_provider!r}; use gemini"
            )
        if not settings.google_api_key:
            raise AgentMisconfigured("GOOGLE_API_KEY (or GEMINI_API_KEY) is required")

        self._timeout_sec = max(5.0, float(settings.agent_timeout_sec))
        self._tools: list[BaseTool] = build_hot_tools(reader)
        self._tools_by_name = {t.name: t for t in self._tools}
        # Key solo desde settings/env; no loguear.
        self._llm = ChatGoogleGenerativeAI(
            model=settings.llm_model,
            google_api_key=settings.google_api_key,
            temperature=settings.llm_temperature,
            timeout=self._timeout_sec,
            max_retries=1,
        ).bind_tools(self._tools)
        log.info(
            "gemini agent ready model=%s timeout_sec=%.0f tools=%s",
            settings.llm_model,
            self._timeout_sec,
            [t.name for t in self._tools],
        )

    def ask(self, question: str) -> AgentAnswer:
        messages: list[BaseMessage] = [
            SystemMessage(content=_SYSTEM),
            HumanMessage(content=question),
        ]
        traces: list[ToolTrace] = []

        try:
            for _ in range(_MAX_STEPS):
                ai = self._llm.invoke(messages)
                if not isinstance(ai, AIMessage):
                    raise AgentFailed("unexpected LLM response type")
                # Conservar AIMessage completo (thought_signature en additional_kwargs).
                messages.append(ai)

                tool_calls = list(ai.tool_calls or [])
                if not tool_calls:
                    answer = _message_text(ai) or (
                        "No pude generar una respuesta a partir de los datos HOT."
                    )
                    return AgentAnswer(answer=answer, tool_traces=tuple(traces))

                for tc in tool_calls:
                    name = str(tc.get("name") or "")
                    args = tc.get("args") if isinstance(tc.get("args"), dict) else {}
                    tid = str(tc.get("id") or "")
                    tool = self._tools_by_name.get(name)
                    if tool is None:
                        observation = f'{{"error":"unknown_tool","tool":"{name}"}}'
                        ok = False
                    else:
                        try:
                            observation = tool.invoke(args)
                            ok = True
                        except StoreUnavailable:
                            raise
                        except Exception as exc:  # noqa: BLE001
                            log.warning("tool %s failed: %s", name, type(exc).__name__)
                            observation = (
                                f'{{"error":"tool_failed","tool":"{name}"}}'
                            )
                            ok = False
                    content = observation if isinstance(observation, str) else str(observation)
                    traces.append(
                        ToolTrace(
                            tool=name or "unknown",
                            args=dict(args),
                            ok=ok,
                            detail=content[:240],
                        )
                    )
                    messages.append(
                        ToolMessage(
                            content=content,
                            tool_call_id=tid or name,
                            name=name or None,
                        )
                    )

            raise AgentFailed("agent exceeded max tool steps")
        except StoreUnavailable:
            raise
        except (AgentFailed, AgentRateLimited, AgentTimeout):
            raise
        except TimeoutError as exc:
            raise AgentTimeout("LLM/agent timed out") from exc
        except Exception as exc:  # noqa: BLE001 — map to domain; never leak secrets
            name = type(exc).__name__
            msg = str(exc).lower()
            if "timeout" in name.lower() or "timeout" in msg or "deadline" in msg:
                raise AgentTimeout("LLM/agent timed out") from exc
            if "ratelimit" in name.lower() or "resource_exhausted" in msg or "429" in msg:
                raise AgentRateLimited("LLM rate limited") from exc
            safe = str(exc).replace("\n", " ")[:200]
            log.warning("agent invoke failed: %s — %s", name, safe)
            raise AgentFailed("agent invoke failed") from exc


def try_build_agent(
    reader: BusPositionReader,
    settings: Settings,
) -> GeminiFleetAgent | None:
    """Construye el agente o None si falta key (API arranca; query → 503)."""
    if not settings.google_api_key:
        log.warning("LLM agent disabled: GOOGLE_API_KEY not set")
        return None
    if settings.llm_provider not in ("gemini", "google", "google_genai"):
        log.warning(
            "LLM agent disabled: unsupported provider=%s",
            settings.llm_provider,
        )
        return None
    try:
        return GeminiFleetAgent(reader, settings)
    except AgentMisconfigured as exc:
        log.warning("LLM agent disabled: %s", exc)
        return None


def _message_text(msg: BaseMessage) -> str:
    content = msg.content
    if isinstance(content, str):
        return content.strip()
    if isinstance(content, list):
        parts: list[str] = []
        for block in content:
            if isinstance(block, str):
                parts.append(block)
            elif isinstance(block, dict) and block.get("type") == "text":
                parts.append(str(block.get("text") or ""))
        return "".join(parts).strip()
    return str(content or "").strip()
