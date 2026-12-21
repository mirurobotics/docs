#!/usr/bin/env python3
"""Add Windows PowerShell examples to device API endpoints."""

from __future__ import annotations

import sys
from pathlib import Path
from typing import Any, Final
from urllib.parse import urlparse

import yaml

from output import write_line

LANG: Final = "powershell"
LABEL: Final = "PowerShell (Windows)"

DISCOVERY_FILE: Final = '"$env:ProgramData\\Miru\\device-api\\device-api.json"'
READ_DISCOVERY_FILE: Final = (
    f"$api = Get-Content -Raw {DISCOVERY_FILE} | ConvertFrom-Json; `"
)
METHODS: Final = ("get", "post", "put", "patch", "delete", "head", "options")


def main() -> None:
    if len(sys.argv) < 2:
        write_line("Usage: python3 add_powershell_samples.py <device-api-spec.yaml>")
        sys.exit(1)

    spec_path = Path(sys.argv[1])
    if not spec_path.exists():
        write_line(f"❌ File not found: {spec_path}")
        sys.exit(1)

    add_powershell_examples(spec_path)


def add_powershell_examples(spec_path: Path) -> None:
    """Add or replace the PowerShell example on every operation in the spec."""
    spec = load_spec(spec_path)
    version_path = api_version_path(spec, spec_path)
    for path, path_item in spec["paths"].items():
        if isinstance(path_item, dict):
            add_path_examples(path, path_item, version_path)
    write_spec(spec_path, spec)


def load_spec(spec_path: Path) -> dict[str, Any]:
    try:
        with spec_path.open(encoding="utf-8") as file:
            spec = yaml.safe_load(file)
    except (OSError, yaml.YAMLError) as err:
        write_line(f"❌ Error reading {spec_path}: {err}")
        sys.exit(1)

    if not isinstance(spec, dict) or "paths" not in spec:
        write_line(f"❌ {spec_path} does not contain an OpenAPI spec with paths")
        sys.exit(1)
    return spec


def api_version_path(spec: dict[str, Any], spec_path: Path) -> str:
    servers = spec.get("servers", [])
    if not servers or not isinstance(servers, list) or "url" not in servers[0]:
        write_line(f"❌ No 'servers' section with a 'url' found in {spec_path}")
        sys.exit(1)
    url: str = servers[0]["url"]
    return urlparse(url).path.rstrip("/")


def add_path_examples(path: str, path_item: dict[str, Any], version_path: str) -> None:
    for method, operation in path_item.items():
        if method in METHODS and isinstance(operation, dict):
            add_example(path, method, operation, version_path)


def add_example(
    path: str, method: str, operation: dict[str, Any], version_path: str
) -> None:
    code_samples = operation.get("x-codeSamples")
    if not isinstance(code_samples, list):
        code_samples = []
        operation["x-codeSamples"] = code_samples

    streaming = is_streaming_operation(operation)
    example = {
        "lang": LANG,
        "label": LABEL,
        "source": build_powershell_command(
            path, method, version_path, streaming=streaming
        ),
    }

    existing = [
        index
        for index, sample in enumerate(code_samples)
        if isinstance(sample, dict) and sample.get("lang", "").lower() == LANG
    ]
    if existing:
        code_samples[existing[0]] = example
        write_line(f"✅ Updated PowerShell example for {method.upper()} {path}")
    else:
        code_samples.insert(insert_index(code_samples), example)
        write_line(f"✅ Added PowerShell example to {method.upper()} {path}")


def is_streaming_operation(operation: dict[str, Any]) -> bool:
    """Return True if the operation produces a text/event-stream response."""
    for resp in operation.get("responses", {}).values():
        content = resp.get("content", {}) if isinstance(resp, dict) else {}
        if "text/event-stream" in content:
            return True
    return False


def build_powershell_command(
    path: str, method: str, version_path: str, *, streaming: bool = False
) -> str:
    """Build a paste-safe PowerShell example that reads the discovery file first."""
    url = f'"http://127.0.0.1:$($api.port){version_path}{path}"'
    if streaming:
        lines = [
            READ_DISCOVERY_FILE,
            "curl.exe --no-buffer `",
            f"  --request {method.upper()} `",
            f"  --url {url} `",
            '  --header "Authorization: Bearer $($api.token)"',
        ]
    else:
        lines = [
            READ_DISCOVERY_FILE,
            f"Invoke-RestMethod -Method {method.capitalize()} `",
            f"  -Uri {url} `",
            '  -Headers @{ Authorization = "Bearer $($api.token)" }',
        ]
    return "\n".join(lines)


def insert_index(code_samples: list[Any]) -> int:
    """Place the PowerShell example right after the curl example, if any."""
    for i, sample in enumerate(code_samples):
        if isinstance(sample, dict) and sample.get("lang", "").lower() == "curl":
            return i + 1
    return 0


def write_spec(spec_path: Path, spec: dict[str, Any]) -> None:
    yaml.add_representer(str, str_presenter)
    try:
        with spec_path.open("w", encoding="utf-8") as file:
            yaml.dump(
                spec,
                file,
                default_flow_style=False,
                sort_keys=False,
                allow_unicode=True,
            )
    except OSError as err:
        write_line(f"❌ Error writing {spec_path}: {err}")
        sys.exit(1)
    write_line(f"\n✅ Updated file: {spec_path}")


def str_presenter(dumper: yaml.Dumper, data: str) -> yaml.ScalarNode:
    if "\n" in data or "\\" in data:
        return dumper.represent_scalar("tag:yaml.org,2002:str", data, style="|")
    return dumper.represent_scalar("tag:yaml.org,2002:str", data)


if __name__ == "__main__":
    main()
