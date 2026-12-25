from pathlib import Path
from typing import Any, Final

import pytest
from conftest import MakeSpec, RunScript

from add_powershell_samples import main
from spec import read_spec

READ_API: Final = (
    '$api = Get-Content -Raw "$env:ProgramData\\Miru\\device-api\\device-api.json"'
    " | ConvertFrom-Json; `\n"
)
DEVICE_SOURCE: Final = (
    f"{READ_API}Invoke-RestMethod -Method Post `\n"
    '  -Uri "http://127.0.0.1:$($api.port)/v0.3/device" `\n'
    '  -Headers @{ Authorization = "Bearer $($api.token)" }'
)
EVENTS_SOURCE: Final = (
    f"{READ_API}curl.exe --no-buffer `\n"
    "  --request GET `\n"
    '  --url "http://127.0.0.1:$($api.port)/v0.3/events" `\n'
    '  --header "Authorization: Bearer $($api.token)"'
)


def test_main_adds_samples(
    device_spec: dict[str, Any], make_spec: MakeSpec, run_script: RunScript
) -> None:
    spec_path = make_spec(device_spec)
    run_script(main, [spec_path])
    device_spec["paths"]["/device"]["post"]["x-codeSamples"] = [_sample(DEVICE_SOURCE)]
    device_spec["paths"]["/events"]["get"]["x-codeSamples"] = [_sample(EVENTS_SOURCE)]
    assert read_spec(spec_path) == device_spec


@pytest.mark.parametrize(
    ("langs", "expected"),
    [
        (["go"], ["powershell", "go"]),
        (["curl", "go"], ["curl", "powershell", "go"]),
        (["go", "PowerShell"], ["go", "powershell"]),
    ],
)
def test_main_places_sample(
    langs: list[str], expected: list[str], make_spec: MakeSpec, run_script: RunScript
) -> None:
    samples = [{"lang": lang, "source": "old"} for lang in langs]
    paths = {"/device": {"post": {"x-codeSamples": samples}}}
    servers = [{"url": "http://localhost/v0.3"}]
    spec_path = make_spec({"servers": servers, "paths": paths})
    run_script(main, [spec_path])
    spec: Any = read_spec(spec_path)
    assert spec["paths"]["/device"]["post"]["x-codeSamples"] == [
        _sample(DEVICE_SOURCE)
        if lang == "powershell"
        else {"lang": lang, "source": "old"}
        for lang in expected
    ]


def _sample(source: str) -> dict[str, str]:
    return {"lang": "powershell", "label": "PowerShell (Windows)", "source": source}


@pytest.mark.parametrize(
    "content",
    [b"\xff", b"[", b"[]", b"servers: [url: a]", b"paths: {}", b"servers: [a]\npaths:"],
)
def test_main_exits_on_unusable_spec(
    content: bytes, tmp_path: Path, run_script: RunScript
) -> None:
    spec_path = tmp_path / "api.yaml"
    spec_path.write_bytes(content)
    with pytest.raises(SystemExit) as exit_info:
        run_script(main, [spec_path])
    assert exit_info.value.code == 1
