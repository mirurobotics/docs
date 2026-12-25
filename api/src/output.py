from __future__ import annotations

import sys


def write_line(message: str) -> None:
    sys.stdout.write(f"{message}\n")
    sys.stdout.flush()
