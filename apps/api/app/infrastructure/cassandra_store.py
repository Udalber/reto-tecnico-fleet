from __future__ import annotations

import logging
from datetime import datetime, timezone
from typing import Any

from cassandra.cluster import Cluster, NoHostAvailable, Session
from cassandra.policies import DCAwareRoundRobinPolicy
from cassandra.query import SimpleStatement

from app.domain.errors import StoreUnavailable
from app.domain.models import BusPosition, MotionStatus

log = logging.getLogger(__name__)

_SELECT_ALL = SimpleStatement(
    """
    SELECT bus_id, lat, lon, speed_kmh, heading_deg, updated_at,
           motion_status, stopped_since, route_id
    FROM bus_latest_position
    """
)

_SELECT_ONE = """
    SELECT bus_id, lat, lon, speed_kmh, heading_deg, updated_at,
           motion_status, stopped_since, route_id
    FROM bus_latest_position
    WHERE bus_id = %s
"""


class CassandraBusStore:
    """Lectura HOT desde fleet_hot.bus_latest_position (SPEC-10-04)."""

    def __init__(
        self,
        contact_points: tuple[str, ...],
        port: int,
        keyspace: str,
        timeout_sec: float = 5.0,
    ) -> None:
        self._contact_points = contact_points
        self._port = port
        self._keyspace = keyspace
        self._timeout_sec = timeout_sec
        self._cluster: Cluster | None = None
        self._session: Session | None = None

    def connect(self) -> None:
        try:
            self._cluster = Cluster(
                contact_points=list(self._contact_points),
                port=self._port,
                # Cassandra 4.x native protocol v5 (evita downgrade warnings del driver).
                protocol_version=5,
                load_balancing_policy=DCAwareRoundRobinPolicy(local_dc="datacenter1"),
                connect_timeout=self._timeout_sec,
            )
            self._session = self._cluster.connect(self._keyspace)
            self._session.default_timeout = self._timeout_sec
        except Exception as exc:  # noqa: BLE001 — surface as StoreUnavailable
            self.close()
            raise StoreUnavailable(f"cassandra connect failed: {exc}") from exc

    def close(self) -> None:
        if self._session is not None:
            try:
                self._session.shutdown()
            except Exception:  # noqa: BLE001
                pass
            self._session = None
        if self._cluster is not None:
            try:
                self._cluster.shutdown()
            except Exception:  # noqa: BLE001
                pass
            self._cluster = None

    def _require_session(self) -> Session:
        if self._session is None:
            raise StoreUnavailable("cassandra session not connected")
        return self._session

    def ping(self) -> bool:
        try:
            session = self._require_session()
            session.execute("SELECT now() FROM system.local")
            return True
        except Exception as exc:  # noqa: BLE001
            log.warning("cassandra ping failed: %s", type(exc).__name__)
            return False

    def list_all(self) -> list[BusPosition]:
        try:
            session = self._require_session()
            rows = session.execute(_SELECT_ALL)
            return [_row_to_position(r) for r in rows]
        except StoreUnavailable:
            raise
        except (NoHostAvailable, Exception) as exc:
            raise StoreUnavailable(f"cassandra list failed: {exc}") from exc

    def get_by_id(self, bus_id: str) -> BusPosition | None:
        try:
            session = self._require_session()
            row = session.execute(_SELECT_ONE, [bus_id]).one()
            if row is None:
                return None
            return _row_to_position(row)
        except StoreUnavailable:
            raise
        except (NoHostAvailable, Exception) as exc:
            raise StoreUnavailable(f"cassandra get failed: {exc}") from exc


def _row_to_position(row: Any) -> BusPosition:
    motion = _normalize_motion(getattr(row, "motion_status", None))
    return BusPosition(
        bus_id=row.bus_id,
        lat=float(row.lat),
        lon=float(row.lon),
        speed_kmh=_opt_float(row.speed_kmh),
        heading_deg=_opt_float(row.heading_deg),
        updated_at=_ensure_aware(row.updated_at),
        motion_status=motion,
        stopped_since=_ensure_aware(row.stopped_since) if row.stopped_since else None,
        route_id=row.route_id if row.route_id else None,
    )


def _normalize_motion(raw: str | None) -> MotionStatus:
    if raw in ("moving", "stopped", "unknown"):
        return raw  # type: ignore[return-value]
    return "unknown"


def _opt_float(value: Any) -> float | None:
    if value is None:
        return None
    return float(value)


def _ensure_aware(dt: datetime) -> datetime:
    if dt.tzinfo is None:
        return dt.replace(tzinfo=timezone.utc)
    return dt
