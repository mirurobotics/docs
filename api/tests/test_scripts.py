import runpy
from types import ModuleType
from typing import Any

import pytest
from conftest import RunScript, WriteSpec

import add_powershell_samples
import add_unix_socket_curl
import generate_event_pages
import inject_scopes


@pytest.mark.parametrize(
    "script",
    [
        add_powershell_samples,
        add_unix_socket_curl,
        generate_event_pages,
        inject_scopes,
    ],
)
@pytest.mark.parametrize("args", [[], ["missing.yaml", "events"]])
def test_script_exits_without_spec(
    script: ModuleType, args: list[object], run_script: RunScript
) -> None:
    path = str(script.__file__)
    with pytest.raises(SystemExit) as exit_info:
        run_script(lambda: _run_as_program(path), args)
    assert exit_info.value.code == 1


def _run_as_program(path: str) -> None:
    runpy.run_path(path, run_name="__main__")


@pytest.mark.parametrize("script", [add_powershell_samples, add_unix_socket_curl])
def test_script_exits_when_write_fails(
    script: ModuleType,
    device_spec: dict[str, Any],
    write_spec: WriteSpec,
    run_script: RunScript,
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    def fail(*_args: object) -> None:
        raise OSError

    monkeypatch.setattr(script, "write_spec", fail)
    with pytest.raises(SystemExit) as exit_info:
        run_script(script.main, [write_spec(device_spec)])
    assert exit_info.value.code == 1
