"""MySQL / MariaDB adapter.

Depends only on :mod:`pymysql` (pure Python, no C extension), which installs
from a small offline wheel — suitable for restricted cloud desktops.
"""

from __future__ import annotations

import datetime
import decimal
import os
import sys
import time
import uuid
from typing import Any, Sequence

# Offline build: PyMySQL is vendored under console/vendor, no pip install.
# Inserted at position 0 so the vendored copy wins over any site-packages.
_VENDOR_DIR = os.path.normpath(
    os.path.join(os.path.dirname(__file__), "..", "vendor")
)
if _VENDOR_DIR not in sys.path:
    sys.path.insert(0, _VENDOR_DIR)

import pymysql  # noqa: E402
import pymysql.cursors  # noqa: E402

from .base import DBDriver, QueryResult

_SYSTEM_SCHEMAS = {"information_schema", "performance_schema", "mysql", "sys"}
_READONLY_PREFIXES = ("select", "show", "desc", "describe", "explain", "with")


def json_safe(value: Any) -> Any:
    """Convert MySQL-specific Python types to JSON-friendly values."""

    if value is None:
        return None
    if isinstance(value, (datetime.datetime, datetime.date, datetime.time)):
        return value.isoformat()
    if isinstance(value, decimal.Decimal):
        return str(value)
    if isinstance(value, (bytes, bytearray)):
        return value.hex()
    if isinstance(value, uuid.UUID):
        return str(value)
    if isinstance(value, (set, frozenset)):
        return list(value)
    if isinstance(value, tuple):
        return list(value)
    return value


class MysqlDriver(DBDriver):
    driver_name = "mysql"

    def __init__(self) -> None:
        self._conn: pymysql.connections.Connection | None = None

    # ------------------------------------------------------------------ core

    def connect(self, profile: dict[str, Any]) -> None:
        self.close()
        self._conn = pymysql.connect(
            host=profile.get("host", "127.0.0.1"),
            port=int(profile.get("port", 3306)),
            user=profile.get("user", ""),
            password=profile.get("password", ""),
            database=profile.get("database") or None,
            charset=profile.get("charset", "utf8mb4"),
            connect_timeout=int(profile.get("connect_timeout", 8)),
            read_timeout=int(profile.get("read_timeout", 30)),
            cursorclass=pymysql.cursors.DictCursor,
            autocommit=True,
        )

    def close(self) -> None:
        if self._conn is not None:
            try:
                self._conn.close()
            except Exception:
                pass
            self._conn = None

    def ping(self) -> bool:
        if self._conn is None:
            return False
        self._conn.ping(reconnect=True)
        return True

    # ------------------------------------------------------------------ schema

    def databases(self) -> list[str]:
        assert self._conn is not None
        with self._conn.cursor() as cur:
            cur.execute("SHOW DATABASES")
            rows = cur.fetchall()
        names = [row["Database"] for row in rows]
        return [n for n in names if n not in _SYSTEM_SCHEMAS]

    def tables(self, schema: str) -> list[dict[str, str]]:
        assert self._conn is not None
        with self._conn.cursor() as cur:
            cur.execute(
                "SELECT TABLE_NAME AS name, TABLE_TYPE AS type "
                "FROM information_schema.TABLES "
                "WHERE TABLE_SCHEMA = %s ORDER BY TABLE_NAME",
                (schema,),
            )
            return list(cur.fetchall())

    def columns(self, schema: str, table: str) -> list[dict[str, Any]]:
        assert self._conn is not None
        with self._conn.cursor() as cur:
            cur.execute(
                "SELECT COLUMN_NAME AS name, DATA_TYPE AS type, "
                "IS_NULLABLE AS nullable, COLUMN_DEFAULT AS default_value, "
                "COLUMN_COMMENT AS comment, COLUMN_KEY AS `key` "
                "FROM information_schema.COLUMNS "
                "WHERE TABLE_SCHEMA = %s AND TABLE_NAME = %s "
                "ORDER BY ORDINAL_POSITION",
                (schema, table),
            )
            return list(cur.fetchall())

    # ------------------------------------------------------------------ query

    def run_query(
        self,
        sql: str,
        params: Sequence[Any] | None = None,
        page: int = 1,
        page_size: int = 100,
        readonly: bool = True,
    ) -> QueryResult:
        assert self._conn is not None
        stripped = sql.strip().rstrip(";").strip()
        if not stripped:
            raise ValueError("empty SQL statement")

        if readonly and not stripped.lower().startswith(_READONLY_PREFIXES):
            raise ValueError(
                "read-only mode: only SELECT / SHOW / DESCRIBE / EXPLAIN are allowed"
            )

        started = time.perf_counter()
        with self._conn.cursor() as cur:
            cur.execute(stripped, params or ())
            raw_rows = cur.fetchall()
            columns = [desc[0] for desc in cur.description] if cur.description else []

        total = len(raw_rows)
        page = max(page, 1)
        page_size = max(min(page_size, 500), 1)
        start = (page - 1) * page_size
        page_rows = raw_rows[start : start + page_size]
        rows = [
            {col: json_safe(row.get(col)) for col in columns} for row in page_rows
        ]
        duration_ms = (time.perf_counter() - started) * 1000

        return QueryResult(
            columns=columns,
            rows=rows,
            total=total,
            page=page,
            page_size=page_size,
            duration_ms=round(duration_ms, 2),
            truncated=total > page_size,
        )
