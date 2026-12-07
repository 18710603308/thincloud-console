"""Driver registry.

Adding a datasource = import the adapter here and append to :data:`DRIVERS`.
"""

from __future__ import annotations

from .base import DBDriver
from .mysql import MysqlDriver

DRIVERS: dict[str, type[DBDriver]] = {
    MysqlDriver.driver_name: MysqlDriver,
}


def available_drivers() -> list[str]:
    return sorted(DRIVERS)


def get_driver(kind: str) -> DBDriver:
    """Instantiate a driver by its kind key.

    Raises:
        ValueError: if the kind is not registered.
    """

    try:
        return DRIVERS[kind]()
    except KeyError:
        raise ValueError(
            f"unsupported datasource kind: {kind!r}; available: {available_drivers()}"
        ) from None
