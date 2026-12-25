import runpy
from pathlib import Path
from types import ModuleType
from typing import Any

import pytest
from conftest import MakeSpec, RunScript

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
    make_spec: MakeSpec,
    run_script: RunScript,
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    def fail(*_args: object) -> None:
        raise OSError

    monkeypatch.setattr(script, "write_spec", fail)
    with pytest.raises(SystemExit) as exit_info:
        run_script(script.main, [make_spec(device_spec)])
    assert exit_info.value.code == 1


@pytest.mark.parametrize(
    ("script", "rest"),
    [
        (add_unix_socket_curl, "info: {}\n"),
        (add_unix_socket_curl, "servers: [{url: http://localhost}]\npaths: {}\n"),
        (inject_scopes, "info: {}\n"),
        (inject_scopes, "paths: {/devices: {get: {summary: List}}}\n"),
    ],
)
def test_main_leaves_spec_with_nothing_to_add(
    script: ModuleType, rest: str, tmp_path: Path, run_script: RunScript
) -> None:
    spec_path = tmp_path / "api.yaml"
    spec_path.write_text(f"# kept\n{rest}")
    run_script(script.main, [spec_path])
    assert spec_path.read_text() == f"# kept\n{rest}"
