"""Use case: pregunta NL → agente (tools HOT)."""

from __future__ import annotations

from app.domain.errors import AgentMisconfigured
from app.domain.models import AgentAnswer
from app.domain.ports import FleetAgent


def ask_fleet_agent(agent: FleetAgent | None, question: str) -> AgentAnswer:
    q = (question or "").strip()
    if not q:
        raise AgentMisconfigured("question must be a non-empty string")
    if agent is None:
        raise AgentMisconfigured("LLM agent not configured (missing API key or provider)")
    return agent.ask(q)
