#!/usr/bin/env python3
"""Add PowerShell examples that call loopback TCP with the discovery file's token."""

from __future__ import annotations

import sys
from pathlib import Path
from typing import Any, Final
from urllib.parse import urlparse

import yaml

from output import write_line
from spec import (
    Operation,
    code_presenter,
    is_streaming,
    operation_label,
    operations,
    read_spec,
    write_spec,
)

LANG: Final = "powershell"
LABEL: Final = "PowerShell (Windows)"

DISCOVERY_FILE: Final = '"$env:ProgramData\\Miru\\device-api\\device-api.json"'
READ_DISCOVERY_FILE: Final = (
    f"$api = Get-Content -Raw {DISCOVERY_FILE} | ConvertFrom-Json; `"
)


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
    for operation in operations(spec):
        add_example(operation, version_path)
    save_spec(spec_path, spec)


def load_spec(spec_path: Path) -> dict[str, Any]:
    try:
        spec = read_spec(spec_path)
    except (OSError, ValueError, yaml.YAMLError) as err:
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


def add_example(operation: Operation, version_path: str) -> None:
    code_samples = operation.body.get("x-codeSamples")
    if not isinstance(code_samples, list):
        code_samples = []
        operation.body["x-codeSamples"] = code_samples

    streaming = is_streaming(operation)
    example = {
        "lang": LANG,
        "label": LABEL,
        "source": build_powershell_command(
            operation.path, operation.method, version_path, streaming=streaming
        ),
    }

    existing = [
        index
        for index, sample in enumerate(code_samples)
        if isinstance(sample, dict) and sample.get("lang", "").lower() == LANG
    ]
    if existing:
        code_samples[existing[0]] = example
        write_line(f"✅ Updated PowerShell example for {operation_label(operation)}")
    else:
        code_samples.insert(insert_index(code_samples), example)
        write_line(f"✅ Added PowerShell example to {operation_label(operation)}")


def build_powershell_command(
    path: str, method: str, version_path: str, *, streaming: bool = False
) -> str:
    """Build a paste-safe PowerShell example; streaming endpoints use curl.exe."""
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


def save_spec(spec_path: Path, spec: dict[str, Any]) -> None:
    try:
        write_spec(spec_path, spec, code_presenter)
    except OSError as err:
        write_line(f"❌ Error writing {spec_path}: {err}")
        sys.exit(1)
    write_line(f"\n✅ Updated file: {spec_path}")


if __name__ == "__main__":
    main()
