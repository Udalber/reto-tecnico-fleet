from __future__ import annotations

from typing import Protocol

from app.domain.models import AgentAnswer, BusPosition


class BusPositionReader(Protocol):
    """Puerto de lectura HOT (implementado por Cassandra)."""

    def list_all(self) -> list[BusPosition]:
        """Todas las últimas posiciones. Raise StoreUnavailable on infra failure."""
        ...

    def get_by_id(self, bus_id: str) -> BusPosition | None:
        """None si no existe. Raise StoreUnavailable on infra failure."""
        ...

    def ping(self) -> bool:
        """True si el store responde."""
        ...


class FleetAgent(Protocol):
    """Puerto del agente NL (LangChain/Gemini + tools HOT)."""

    def ask(self, question: str) -> AgentAnswer:
        """Respuesta grounded en tools. Raise Agent* / StoreUnavailable."""
        ...
