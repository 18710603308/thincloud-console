#!/usr/bin/env python3
"""CLI wrapper for thincloud-console connection profiles.

Subcommands:
    list                     list profiles (passwords redacted)
    show --name NAME         show one profile (redacted)
    add --name NAME [opts]   create / update a profile
    remove --name NAME       delete a profile

Examples:
    profile.py add --name dev --kind mysql --host 127.0.0.1 --port 3306 \\
        --user dev --password '********' --database app
"""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

# skill/thincloud-devkit/scripts/ -> repository root
REPO_ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(REPO_ROOT))

from console import config  # noqa: E402


def _cmd_list(_: argparse.Namespace) -> None:
    profiles = config.mask_profiles(config.load_profiles())
    if not profiles:
        print("(无配置)")
        return
    print(json.dumps(profiles, ensure_ascii=False, indent=2))


def _cmd_show(args: argparse.Namespace) -> None:
    profiles = config.mask_profiles(config.load_profiles())
    if args.name not in profiles:
        print(f"配置不存在: {args.name}", file=sys.stderr)
        sys.exit(1)
    print(json.dumps(profiles[args.name], ensure_ascii=False, indent=2))


def _cmd_add(args: argparse.Namespace) -> None:
    profile = {
        "kind": args.kind,
        "host": args.host,
        "port": args.port,
        "user": args.user,
        "password": args.password,
        "database": args.database,
        "charset": args.charset,
        "connect_timeout": args.connect_timeout,
        "read_timeout": args.read_timeout,
    }
    profile = {k: v for k, v in profile.items() if v is not None}
    config.save_profile(args.name, profile)
    print(f"已保存配置: {args.name}")


def _cmd_remove(args: argparse.Namespace) -> None:
    if not config.delete_profile(args.name):
        print(f"配置不存在: {args.name}", file=sys.stderr)
        sys.exit(1)
    print(f"已删除配置: {args.name}")


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description="Manage thincloud-console profiles")
    sub = parser.add_subparsers(dest="command", required=True)

    sub.add_parser("list", help="list profiles")

    show = sub.add_parser("show", help="show one profile")
    show.add_argument("--name", required=True)

    add = sub.add_parser("add", help="create / update a profile")
    add.add_argument("--name", required=True)
    add.add_argument("--kind", default="mysql")
    add.add_argument("--host", default="127.0.0.1")
    add.add_argument("--port", type=int, default=3306)
    add.add_argument("--user", default="")
    add.add_argument("--password", default="")
    add.add_argument("--database", default="")
    add.add_argument("--charset", default="utf8mb4")
    add.add_argument("--connect_timeout", type=int, default=8)
    add.add_argument("--read_timeout", type=int, default=30)

    remove = sub.add_parser("remove", help="delete a profile")
    remove.add_argument("--name", required=True)

    return parser


def main() -> None:
    parser = build_parser()
    args = parser.parse_args()
    handlers = {
        "list": _cmd_list,
        "show": _cmd_show,
        "add": _cmd_add,
        "remove": _cmd_remove,
    }
    handlers[args.command](args)


if __name__ == "__main__":
    main()
