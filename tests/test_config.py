import json
import os
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from console import config


class ConfigTest(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = tempfile.TemporaryDirectory()
        os.environ["THINCLOUD_CONFIG_DIR"] = self.tmp.name

    def tearDown(self) -> None:
        self.tmp.cleanup()
        os.environ.pop("THINCLOUD_CONFIG_DIR", None)

    def test_save_load_delete_profile(self) -> None:
        config.save_profile("p1", {"kind": "mysql", "host": "db", "password": "secret"})
        profiles = config.load_profiles()
        self.assertIn("p1", profiles)
        self.assertEqual(profiles["p1"]["password"], "secret")

        self.assertTrue(config.delete_profile("p1"))
        self.assertEqual(config.load_profiles(), {})
        self.assertFalse(config.delete_profile("p1"))

    def test_mask_profiles_redacts_password(self) -> None:
        config.save_profile("p1", {"kind": "mysql", "password": "secret"})
        masked = config.mask_profiles(config.load_profiles())
        self.assertEqual(masked["p1"]["password"], config.REDACTED)

    def test_broken_file_returns_empty(self) -> None:
        path = config.profiles_path()
        path.write_text("{not json", encoding="utf-8")
        self.assertEqual(config.load_profiles(), {})


if __name__ == "__main__":
    unittest.main()
