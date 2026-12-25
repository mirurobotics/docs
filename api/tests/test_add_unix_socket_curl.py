from pathlib import Path
from typing import Any, Final

import pytest
from conftest import RunScript, WriteSpec

from add_unix_socket_curl import main
from spec import read_spec

DEVICE_SOURCE: Final = (
    "curl \\\n"
    "  --unix-socket /run/miru/miru.sock \\\n"
    "  --request GET \\\n"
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
    device_spec: dict[str, Any], write_spec: WriteSpec, run_script: RunScript
) -> None:
    other = {"lang": "go"}
    device_spec["paths"]["/device"]["get"]["x-codeSamples"] = [other]
    spec_path = write_spec(device_spec)
    run_script(main, [spec_path])
    samples = [_curl(DEVICE_SOURCE), other]
    device_spec["paths"]["/device"]["get"]["x-codeSamples"] = samples
    device_spec["paths"]["/events"]["get"]["x-codeSamples"] = [_curl(EVENTS_SOURCE)]
    assert read_spec(spec_path) == device_spec


def test_main_replaces_existing_curl(
    write_spec: WriteSpec, run_script: RunScript
) -> None:
    other = {"lang": "go"}
    old = {"lang": "cURL", "source": "curl old"}
    spec = {
        "servers": [{"url": "http://localhost/v0.3"}],
        "paths": {"/device": {"get": {"x-codeSamples": [other, old]}}},
    }
    spec_path = write_spec(spec)
    run_script(main, [spec_path])
    expected = {"/device": {"get": {"x-codeSamples": [other, _curl(DEVICE_SOURCE)]}}}
    assert read_spec(spec_path) == {**spec, "paths": expected}


def _curl(source: str) -> dict[str, str]:
    return {"lang": "curl", "label": "curl (Linux)", "source": source}


@pytest.mark.parametrize(
    "spec",
    [
        {"info": {}},
        {"servers": [{"url": "http://localhost"}], "paths": {}},
    ],
)
def test_main_leaves_spec_without_operations(
    spec: object, write_spec: WriteSpec, run_script: RunScript
) -> None:
    spec_path = write_spec(spec)
    before = spec_path.read_bytes()
    run_script(main, [spec_path])
    assert spec_path.read_bytes() == before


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
