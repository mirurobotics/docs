from pathlib import Path
from typing import Any, Final

import pytest
from conftest import RunScript, WriteSpec

from inject_scopes import main
from spec import read_spec

TABLE: Final = (
    "| Scope | Required |\n"
    "|-------|----------|\n"
    "| `devices:read` | Yes |\n"
    "| `releases:read` | When expanding |\n"
    "| `users:read` | No |"
)


def _scopes() -> list[dict[str, Any]]:
    return [
        {"slug": "devices:read", "required": True},
        {"slug": "releases:read", "condition": "When expanding"},
        {"slug": "users:read"},
    ]


@pytest.mark.parametrize(
    ("body", "expected"),
    [
        ({"x-scopes": _scopes()}, {"x-mint": {"content": f"{TABLE}\n"}}),
        (
            {"x-scopes": _scopes(), "x-mint": "invalid"},
            {"x-mint": {"content": f"{TABLE}\n"}},
        ),
        (
            {"x-scopes": _scopes(), "x-mint": {"href": "/a", "content": "Note"}},
            {"x-mint": {"href": "/a", "content": f"{TABLE}\n\nNote"}},
        ),
        (
            {"x-scopes": _scopes(), "x-mint": {"content": f"{TABLE}\n"}},
            {"x-mint": {"content": f"{TABLE}\n"}},
        ),
        ({"x-scopes": []}, {}),
    ],
)
def test_main_replaces_scopes(
    body: dict[str, Any],
    expected: dict[str, Any],
    write_spec: WriteSpec,
    run_script: RunScript,
) -> None:
    spec_path = write_spec({"paths": {"/devices": {"get": body}}})
    run_script(main, [spec_path])
    assert read_spec(spec_path) == {"paths": {"/devices": {"get": expected}}}


@pytest.mark.parametrize(
    "rest", ["info: {}\n", "paths: {/devices: {get: {summary: List}}}\n"]
)
def test_main_leaves_spec_without_scopes(
    rest: str, tmp_path: Path, run_script: RunScript
) -> None:
    spec_path = tmp_path / "api.yaml"
    spec_path.write_text(f"# kept\n{rest}")
    run_script(main, [spec_path])
    assert spec_path.read_text() == f"# kept\n{rest}"
