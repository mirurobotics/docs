from pathlib import Path
from typing import Any, Final

import pytest
from conftest import MakeSpec, RunScript

from add_unix_socket_curl import main
from spec import read_spec

DEVICE_SOURCE: Final = (
    "curl \\\n"
    "  --unix-socket /run/miru/miru.sock \\\n"
    "  --request POST \\\n"
    "  --url http://localhost/v0.3/device"
)
EVENTS_SOURCE: Final = (
    "curl \\\n"
    "  --no-buffer \\\n"
    "  --unix-socket /run/miru/miru.sock \\\n"
    "  --request GET \\\n"
    "  --url http://localhost/v0.3/events"
)


def test_main_puts_curl_first(
    device_spec: dict[str, Any], make_spec: MakeSpec, run_script: RunScript
) -> None:
    other = {"lang": "go"}
    device_spec["paths"]["/device"]["post"]["x-codeSamples"] = [other]
    spec_path = make_spec(device_spec)
    run_script(main, [spec_path])
    samples = [_curl(DEVICE_SOURCE), other]
    device_spec["paths"]["/device"]["post"]["x-codeSamples"] = samples
    device_spec["paths"]["/events"]["get"]["x-codeSamples"] = [_curl(EVENTS_SOURCE)]
    assert read_spec(spec_path) == device_spec


def test_main_replaces_existing_curl(
    make_spec: MakeSpec, run_script: RunScript
) -> None:
    other = {"lang": "go"}
    old = {"lang": "cURL", "source": "curl old"}
    spec = {
        "servers": [{"url": "http://localhost/v0.3"}],
        "paths": {"/device": {"post": {"x-codeSamples": [other, "text", old]}}},
    }
    spec_path = make_spec(spec)
    run_script(main, [spec_path])
    expected = {
        "/device": {"post": {"x-codeSamples": [other, "text", _curl(DEVICE_SOURCE)]}}
    }
    assert read_spec(spec_path) == {**spec, "paths": expected}


def _curl(source: str) -> dict[str, str]:
    return {"lang": "curl", "label": "curl (Linux)", "source": source}


@pytest.mark.parametrize(
    "rest", ["info: {}\n", "servers: [{url: http://localhost}]\npaths: {}\n"]
)
def test_main_leaves_spec_without_operations(
    rest: str, tmp_path: Path, run_script: RunScript
) -> None:
    spec_path = tmp_path / "api.yaml"
    spec_path.write_text(f"# kept\n{rest}")
    run_script(main, [spec_path])
    assert spec_path.read_text() == f"# kept\n{rest}"


@pytest.mark.parametrize(
    ("content", "code"),
    [
        (b"", 0),
        (b"\xff", 1),
        (b"a: [", 1),
        (b"# only a comment\n", 1),
        (b"- a\n", 1),
        (b"paths: {}\n", 1),
        (b"servers: [{}]\npaths: {}\n", 1),
    ],
)
def test_main_exits_on_unusable_spec(
    content: bytes, code: int, tmp_path: Path, run_script: RunScript
) -> None:
    spec_path = tmp_path / "api.yaml"
    spec_path.write_bytes(content)
    with pytest.raises(SystemExit) as exit_info:
        run_script(main, [spec_path])
    assert exit_info.value.code == code
