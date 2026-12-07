import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from console.drivers.registry import available_drivers, get_driver
from console.drivers.mysql import MysqlDriver, json_safe


class RegistryTest(unittest.TestCase):
    def test_mysql_registered(self) -> None:
        self.assertIn("mysql", available_drivers())
        driver = get_driver("mysql")
        self.assertIsInstance(driver, MysqlDriver)

    def test_unknown_driver_raises(self) -> None:
        with self.assertRaises(ValueError):
            get_driver("oracle")

    def test_json_safe_conversions(self) -> None:
        import datetime
        import decimal
        import uuid

        self.assertIsNone(json_safe(None))
        self.assertEqual(json_safe(datetime.date(2026, 12, 7)), "2026-12-07")
        self.assertEqual(json_safe(decimal.Decimal("1.20")), "1.20")
        self.assertEqual(json_safe(b"\x01\xab"), "01ab")
        self.assertEqual(json_safe({1, 2}), [1, 2])
        uid = uuid.uuid4()
        self.assertEqual(json_safe(uid), str(uid))
        self.assertEqual(json_safe("keep"), "keep")


if __name__ == "__main__":
    unittest.main()
