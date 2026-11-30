class DomainError(Exception):
    """Base domain error."""


class BusNotFound(DomainError):
    def __init__(self, bus_id: str) -> None:
        self.bus_id = bus_id
        super().__init__(f"bus not found: {bus_id}")


class StoreUnavailable(DomainError):
    """Cassandra (u otro store HOT) no reachable / timeout."""

    def __init__(self, message: str = "hot store unavailable") -> None:
        super().__init__(message)


class AgentMisconfigured(DomainError):
    """LLM provider/key/model ausente o no soportado."""

    def __init__(self, message: str = "agent misconfigured") -> None:
        super().__init__(message)


class AgentTimeout(DomainError):
    """El agente excedió el timeout configurado."""

    def __init__(self, message: str = "agent timeout") -> None:
        super().__init__(message)


class AgentFailed(DomainError):
    """Fallo del LLM o del loop de tools (sin filtrar secretos al cliente)."""

    def __init__(self, message: str = "agent failed") -> None:
        super().__init__(message)


class AgentRateLimited(DomainError):
    """Cuota / rate limit del provider LLM."""

    def __init__(self, message: str = "LLM rate limited") -> None:
        super().__init__(message)
