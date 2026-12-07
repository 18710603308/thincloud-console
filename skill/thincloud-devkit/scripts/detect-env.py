#!/usr/bin/env python3
"""Detect the current environment for thincloud-devkit decisions.

Reports OS / architecture / RAM / available language runtimes / key Python
modules. Works on Linux, Windows and macOS; unknown values are reported as
``null`` rather than guessed.

Usage:
    detect-env.py [--json]
"""

from __future__ import annotations

import argparse
import ctypes
import json
import platform
import subprocess
import sys
from pathlib import Path
from typing import Any


def _ram_mb() -> int | None:
    system = platform.system()
    try:
        if system == "Linux":
            for line in Path("/proc/meminfo").read_text().splitlines():
                if line.startswith("MemTotal:"):
                    return int(line.split()[1]) // 1024
        elif system == "Windows":
            class MemoryStatus(ctypes.Structure):
                _fields_ = [
                    ("dwLength", ctypes.c_ulong),
                    ("dwMemoryLoad", ctypes.c_ulong),
                    ("ullTotalPhys", ctypes.c_ulonglong),
                    ("ullAvailPhys", ctypes.c_ulonglong),
                    ("ullTotalPageFile", ctypes.c_ulonglong),
                    ("ullAvailPageFile", ctypes.c_ulonglong),
                    ("ullTotalVirtual", ctypes.c_ulonglong),
                    ("ullAvailVirtual", ctypes.c_ulonglong),
                    ("sullAvailExtendedVirtual", ctypes.c_ulonglong),
                ]

            status = MemoryStatus()
            status.dwLength = ctypes.sizeof(MemoryStatus)
            ctypes.windll.kernel32.GlobalMemoryStatusEx(ctypes.byref(status))
            return status.ullTotalPhys // (1024 * 1024)
        elif system == "Darwin":
            out = subprocess.run(
                ["sysctl", "-n", "hw.memsize"], capture_output=True, text=True, timeout=5
            )
            return int(out.stdout.strip()) // (1024 * 1024)
    except Exception:
        return None
    return None


def _run_version(cmd: list[str]) -> str | None:
    try:
        out = subprocess.run(cmd, capture_output=True, text=True, timeout=5)
        line = (out.stdout or out.stderr).strip().splitlines()
        return line[0] if line else None
    except (FileNotFoundError, subprocess.TimeoutExpired):
        return None


def _python_module_present(module: str) -> bool:
    try:
        __import__(module)
        return True
    except ImportError:
        return False


def collect() -> dict[str, Any]:
    return {
        "os": {
            "system": platform.system(),
            "release": platform.release(),
            "arch": platform.machine(),
            "processor": platform.processor(),
        },
        "ram_mb": _ram_mb(),
        "runtimes": {
            "python": sys.version.split()[0],
            "java": _run_version(["java", "-version"]),
            "node": _run_version(["node", "-v"]),
        },
        "python_modules": {
            "pymysql": _python_module_present("pymysql"),
        },
    }


def main() -> None:
    parser = argparse.ArgumentParser(description="Detect thincloud-devkit environment")
    parser.add_argument("--json", action="store_true", help="output JSON")
    args = parser.parse_args()

    info = collect()
    if args.json:
        print(json.dumps(info, ensure_ascii=False, indent=2))
        return

    print("== 系统 ==")
    print(f"  {info['os']['system']} {info['os']['release']} ({info['os']['arch']})")
    print(f"  内存: {info['ram_mb']} MB" if info["ram_mb"] else "  内存: 未知")
    print("== 运行时 ==")
    for name, version in info["runtimes"].items():
        print(f"  {name}: {version or '未安装'}")
    print("== Python 模块 ==")
    for name, present in info["python_modules"].items():
        print(f"  {name}: {'已安装' if present else '缺失'}")


if __name__ == "__main__":
    main()
