"""Local connection-profile storage.

Profiles live in ``~/.thincloud/profiles.json`` (override with
``THINCLOUD_CONFIG_DIR``). The file is written with owner-only permissions on
POSIX systems; passwords are redacted whenever profiles are returned to the UI.
"""

from __future__ import annotations

import json
import os
import stat
from pathlib import Path
from typing import Any

REDACTED = "********"


def config_dir() -> Path:
    path = Path(os.environ.get("THINCLOUD_CONFIG_DIR", Path.home() / ".thincloud"))
    path.mkdir(parents=True, exist_ok=True)
    return path


def profiles_path() -> Path:
    return config_dir() / "profiles.json"


def load_profiles() -> dict[str, dict[str, Any]]:
    path = profiles_path()
    if not path.exists():
        return {}
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError:
        return {}


def save_profile(name: str, profile: dict[str, Any]) -> None:
    profiles = load_profiles()
    profiles[name] = profile
    path = profiles_path()
    path.write_text(
        json.dumps(profiles, ensure_ascii=False, indent=2), encoding="utf-8"
    )
    try:
        path.chmod(stat.S_IRUSR | stat.S_IWUSR)
    except OSError:
        pass


def delete_profile(name: str) -> bool:
    profiles = load_profiles()
    if name not in profiles:
        return False
    del profiles[name]
    path = profiles_path()
    path.write_text(
        json.dumps(profiles, ensure_ascii=False, indent=2), encoding="utf-8"
    )
    return True


def mask_profiles(
    profiles: dict[str, dict[str, Any]],
) -> dict[str, dict[str, Any]]:
    """Return a copy with passwords redacted for client-side display."""

    masked: dict[str, dict[str, Any]] = {}
    for name, profile in profiles.items():
        item = dict(profile)
        if item.get("password"):
            item["password"] = REDACTED
        masked[name] = item
    return masked
