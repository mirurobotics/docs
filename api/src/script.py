from __future__ import annotations

from collections.abc import Callable

from output import write_line


class ScriptError(Exception):
    pass


def run_script(run: Callable[[], None]) -> int:
    try:
        run()
    except ScriptError as err:
        write_line(str(err))
        return 1
    return 0
