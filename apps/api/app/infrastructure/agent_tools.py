"""LangChain tools — solo lectura Cassandra vía BusPositionReader."""

from __future__ import annotations

from typing import Any

from langchain_core.tools import StructuredTool
from pydantic import BaseModel, Field

from app.application import agent_fleet
from app.domain.ports import BusPositionReader


class GetBusStateArgs(BaseModel):
    bus_id: str = Field(description="Identificador del bus, p.ej. BUS-042")


class ListStoppedArgs(BaseModel):
    min_minutes: float = Field(
        default=20.0,
        ge=0,
        description="Mínimo de minutos detenido (default 20)",
    )


class ListBusesArgs(BaseModel):
    motion_status: str | None = Field(
        default=None,
        description="Filtro opcional: moving | stopped | unknown",
    )
    route_id: str | None = Field(
        default=None,
        description="Filtro opcional por route_id",
    )


def build_hot_tools(reader: BusPositionReader) -> list[StructuredTool]:
    """Tres tools MVP: get_bus_state, list_stopped_buses, list_buses."""

    def _get_bus_state(bus_id: str) -> str:
        return agent_fleet.get_bus_state_json(reader, bus_id)

    def _list_stopped(min_minutes: float = 20.0) -> str:
        return agent_fleet.list_stopped_buses_json(reader, min_minutes=min_minutes)

    def _list_buses(
        motion_status: str | None = None,
        route_id: str | None = None,
    ) -> str:
        return agent_fleet.list_buses_json(
            reader,
            motion_status=motion_status,
            route_id=route_id,
        )

    return [
        StructuredTool.from_function(
            name="get_bus_state",
            description=(
                "Obtiene el estado HOT (última posición) de un bus por bus_id. "
                "Shape agent.tool.bus_state.v1. No inventar IDs."
            ),
            func=_get_bus_state,
            args_schema=GetBusStateArgs,
        ),
        StructuredTool.from_function(
            name="list_stopped_buses",
            description=(
                "Lista buses detenidos (motion_status=stopped) durante al menos "
                "min_minutes (default 20). Usar para preguntas de flota detenida."
            ),
            func=_list_stopped,
            args_schema=ListStoppedArgs,
        ),
        StructuredTool.from_function(
            name="list_buses",
            description=(
                "Lista breve de buses en HOT. Filtros opcionales: motion_status, route_id."
            ),
            func=_list_buses,
            args_schema=ListBusesArgs,
        ),
    ]


def tools_by_name(tools: list[StructuredTool]) -> dict[str, Any]:
    return {t.name: t for t in tools}
