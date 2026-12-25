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


def test_main_skips_empty_spec(tmp_path: Path, run_script: RunScript) -> None:
    spec_path = tmp_path / "api.yaml"
    spec_path.touch()
    with pytest.raises(SystemExit) as exit_info:
        run_script(main, [spec_path])
    assert exit_info.value.code == 0
