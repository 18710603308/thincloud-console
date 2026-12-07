"""Datasource adapter contract.

Every supported database (MySQL today; PostgreSQL / SQLite / Oracle / DM /
KingbaseES ... later) implements the narrow interface defined here. The HTTP
layer and the web UI depend only on this interface, so adding a new datasource
does not touch server or frontend code.

To add a new datasource:

1. Subclass :class:`DBDriver` and implement every abstract method.
2. Register the class in :mod:`console.drivers.registry`.
3. Add a profile example under ``examples/profiles.example.json``.
4. Document connection quirks in ``skill/.../references/extending-datasource.md``.
"""

from __future__ import annotations

from abc import ABC, abstractmethod
from dataclasses import dataclass, field
from typing import Any, Sequence


@dataclass
class QueryResult:
    """Normalized result set returned to the web layer."""

    columns: list[str]
    rows: list[dict[str, Any]]
    total: int
    page: int
    page_size: int
    duration_ms: float
    truncated: bool = False
    notices: list[str] = field(default_factory=list)


class DBDriver(ABC):
    """Minimal, stable adapter interface.

    Implementations must be stateful per session: one instance owns one
    underlying connection for its lifetime.
    """

    @property
    @abstractmethod
    def driver_name(self) -> str:
        """Stable lowercase kind key, e.g. ``"mysql"``."""

    @abstractmethod
    def connect(self, profile: dict[str, Any]) -> None:
        """Open the underlying connection using the given profile."""

    @abstractmethod
    def close(self) -> None:
        """Close the underlying connection (idempotent)."""

    @abstractmethod
    def ping(self) -> bool:
        """Return ``True`` if the connection is alive, reconnecting if safe."""

    @abstractmethod
    def databases(self) -> list[str]:
        """List accessible databases / schemas."""

    @abstractmethod
    def tables(self, schema: str) -> list[dict[str, str]]:
        """List tables and views in a schema."""

    @abstractmethod
    def columns(self, schema: str, table: str) -> list[dict[str, Any]]:
        """Describe columns of a table."""

    @abstractmethod
    def run_query(
        self,
        sql: str,
        params: Sequence[Any] | None = None,
        page: int = 1,
        page_size: int = 100,
        readonly: bool = True,
    ) -> QueryResult:
        """Execute a query and return a normalized :class:`QueryResult`.

        When ``readonly`` is ``True`` the adapter must reject statements that
        write data or alter schema.
        """
