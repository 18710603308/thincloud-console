"""Offline bundle launcher.

Adds the ``app`` directory to ``sys.path`` explicitly (so the embeddable
Python does not rely on PYTHONPATH or site-packages), then starts the console.
"""

import os
import sys

_APP_DIR = os.path.dirname(os.path.abspath(__file__))
if _APP_DIR not in sys.path:
    sys.path.insert(0, _APP_DIR)

from console.__main__ import main  # noqa: E402

if __name__ == "__main__":
    main()
