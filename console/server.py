"""Local HTTP console: tiny JSON API + static single-page UI.

The server binds to ``127.0.0.1`` only. It is a local developer console, not a
multi-user service: do not expose it on a routable interface.
"""

from __future__ import annotations

import csv
import io
import json
import threading
import uuid
from http import HTTPStatus
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Any, Callable

from . import config
from .drivers.registry import get_driver

WEB_DIR = Path(__file__).resolve().parent.parent / "web"

# sid -> driver
_SESSIONS: dict[str, Any] = {}
_SESSION_LOCKS: dict[str, threading.Lock] = {}
_GUARD = threading.Lock()


def _new_session(driver: Any) -> str:
    sid = uuid.uuid4().hex
    with _GUARD:
        _SESSIONS[sid] = driver
        _SESSION_LOCKS[sid] = threading.Lock()
    return sid


def _drop_session(sid: str) -> None:
    with _GUARD:
        driver = _SESSIONS.pop(sid, None)
        _SESSION_LOCKS.pop(sid, None)
    if driver is not None:
        driver.close()


def _resolve_session(sid: str) -> tuple[Any, threading.Lock] | None:
    with _GUARD:
        driver = _SESSIONS.get(sid)
        lock = _SESSION_LOCKS.get(sid)
    if driver is None:
        return None
    return driver, lock


class ConsoleHandler(BaseHTTPRequestHandler):
    server_version = "thincloud-console/0.1"

    # ------------------------------------------------------------- plumbing

    def log_message(self, fmt: str, *args: Any) -> None:  # quiet default log
        return

    def _send_json(self, payload: Any, status: int = HTTPStatus.OK) -> None:
        body = json.dumps(payload, ensure_ascii=False).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        self.wfile.write(body)

    def _read_json(self) -> dict[str, Any]:
        length = int(self.headers.get("Content-Length") or 0)
        if length == 0:
            return {}
        raw = self.rfile.read(length)
        if not raw:
            return {}
        try:
            return json.loads(raw.decode("utf-8"))
        except json.JSONDecodeError as exc:
            raise ValueError(f"invalid JSON body: {exc}") from exc

    def _error(self, message: str, status: int = HTTPStatus.BAD_REQUEST) -> None:
        self._send_json({"ok": False, "error": message}, status)

    # ------------------------------------------------------------- routing

    def do_GET(self) -> None:
        path = self.path.split("?", 1)[0]
        query = self._query_params()

        if path == "/":
            return self._serve_index()
        if path == "/api/health":
            return self._send_json({"ok": True, "status": "up"})
        if path == "/api/profiles":
            return self._send_json({"ok": True, "profiles": config.mask_profiles(config.load_profiles())})

        if path.startswith("/api/sessions/"):
            parts = path.strip("/").split("/")
            # /api/sessions/<sid>/<resource>
            if len(parts) >= 4:
                sid, resource = parts[2], parts[3]
                resolved = _resolve_session(sid)
                if resolved is None:
                    return self._error("session not found", HTTPStatus.NOT_FOUND)
                driver, lock = resolved
                with lock:
                    try:
                        if resource == "databases":
                            return self._send_json({"ok": True, "databases": driver.databases()})
                        if resource == "tables":
                            schema = query.get("schema", "")
                            return self._send_json({"ok": True, "tables": driver.tables(schema)})
                        if resource == "columns":
                            schema, table = query.get("schema", ""), query.get("table", "")
                            return self._send_json({"ok": True, "columns": driver.columns(schema, table)})
                        if resource == "export":
                            return self._export_csv(driver, query.get("sql", ""))
                    except Exception as exc:  # surface driver errors to UI
                        return self._error(str(exc), HTTPStatus.INTERNAL_SERVER_ERROR)

        self._error("not found", HTTPStatus.NOT_FOUND)

    def do_POST(self) -> None:
        path = self.path.split("?", 1)[0]
        try:
            body = self._read_json()
        except ValueError as exc:
            return self._error(str(exc))

        if path == "/api/sessions":
            return self._create_session(body)

        parts = path.strip("/").split("/")
        if path.startswith("/api/sessions/") and len(parts) >= 4 and parts[3] == "query":
            sid = parts[2]
            resolved = _resolve_session(sid)
            if resolved is None:
                return self._error("session not found", HTTPStatus.NOT_FOUND)
            driver, lock = resolved
            with lock:
                try:
                    result = driver.run_query(
                        sql=body.get("sql", ""),
                        params=body.get("params"),
                        page=int(body.get("page", 1)),
                        page_size=int(body.get("page_size", 100)),
                        readonly=bool(body.get("readonly", True)),
                    )
                    return self._send_json({"ok": True, "result": result.__dict__})
                except Exception as exc:
                    return self._error(str(exc), HTTPStatus.INTERNAL_SERVER_ERROR)

        self._error("not found", HTTPStatus.NOT_FOUND)

    def do_PUT(self) -> None:
        path = self.path.split("?", 1)[0]
        parts = path.strip("/").split("/")
        if path.startswith("/api/profiles/") and len(parts) == 3:
            name = parts[2]
            try:
                body = self._read_json()
            except ValueError as exc:
                return self._error(str(exc))
            if not body.get("kind"):
                return self._error("profile requires a 'kind' field")
            config.save_profile(name, body)
            return self._send_json({"ok": True, "name": name})
        self._error("not found", HTTPStatus.NOT_FOUND)

    def do_DELETE(self) -> None:
        path = self.path.split("?", 1)[0]
        parts = path.strip("/").split("/")
        if path.startswith("/api/profiles/") and len(parts) == 3:
            name = parts[2]
            existed = config.delete_profile(name)
            return self._send_json({"ok": existed}, HTTPStatus.OK if existed else HTTPStatus.NOT_FOUND)
        if path.startswith("/api/sessions/") and len(parts) == 3:
            _drop_session(parts[2])
            return self._send_json({"ok": True})
        self._error("not found", HTTPStatus.NOT_FOUND)

    # ------------------------------------------------------------- handlers

    def _create_session(self, body: dict[str, Any]) -> None:
        saved = config.load_profiles()
        profile_name = body.get("profile_name")
        inline = body.get("profile") or {}

        if profile_name and profile_name in saved:
            profile = dict(saved[profile_name])
            profile.update({k: v for k, v in inline.items() if v not in (None, "")})
        elif inline:
            profile = inline
        else:
            return self._error("provide either 'profile_name' or an inline 'profile'")

        kind = profile.get("kind")
        try:
            driver = get_driver(kind)
            driver.connect(profile)
            driver.ping()
        except Exception as exc:
            return self._error(f"connection failed: {exc}", HTTPStatus.BAD_GATEWAY)

        sid = _new_session(driver)
        self._send_json({"ok": True, "session": sid, "kind": kind, "database": profile.get("database")})

    def _export_csv(self, driver: Any, sql: str) -> None:
        result = driver.run_query(sql, readonly=True, page=1, page_size=500)
        buffer = io.StringIO()
        writer = csv.writer(buffer)
        writer.writerow(result.columns)
        for row in result.rows:
            writer.writerow([row.get(col) for col in result.columns])
        body = buffer.getvalue().encode("utf-8-sig")
        self.send_response(HTTPStatus.OK)
        self.send_header("Content-Type", "text/csv; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Content-Disposition", "attachment; filename=\"export.csv\"")
        self.end_headers()
        self.wfile.write(body)

    def _serve_index(self) -> None:
        index = WEB_DIR / "index.html"
        if not index.exists():
            return self._error("frontend missing", HTTPStatus.INTERNAL_SERVER_ERROR)
        body = index.read_bytes()
        self.send_response(HTTPStatus.OK)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        self.wfile.write(body)

    # ------------------------------------------------------------- helpers

    def _query_params(self) -> dict[str, str]:
        if "?" not in self.path:
            return {}
        query = self.path.split("?", 1)[1]
        out: dict[str, str] = {}
        for pair in query.split("&"):
            if "=" in pair:
                key, value = pair.split("=", 1)
                out[key] = value
        return out


def serve(host: str = "127.0.0.1", port: int = 8765) -> None:
    httpd = ThreadingHTTPServer((host, port), ConsoleHandler)
    print(f"thincloud-console listening on http://{host}:{port}")
    try:
        httpd.serve_forever()
    except KeyboardInterrupt:
        httpd.shutdown()
