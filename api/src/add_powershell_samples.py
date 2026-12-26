#!/usr/bin/env python3
"""Add PowerShell examples that call loopback TCP with the discovery file's token."""

from __future__ import annotations

import sys
from pathlib import Path
from typing import Any, Final
from urllib.parse import urlparse

from output import write_line
from script import ScriptError, run_script
from spec import (
    Operation,
    code_presenter,
    is_streaming,
    load_spec,
    operation_label,
    operations,
    save_spec,
    server_url,
)

LANG: Final = "powershell"
LABEL: Final = "PowerShell (Windows)"

DISCOVERY_FILE: Final = '"$env:ProgramData\\Miru\\device-api\\device-api.json"'
READ_DISCOVERY_FILE: Final = (
    f"$api = Get-Content -Raw {DISCOVERY_FILE} | ConvertFrom-Json; `"
)


def main() -> None:
    if len(sys.argv) < 2:
        raise ScriptError(
            "Usage: python3 add_powershell_samples.py <device-api-spec.yaml>"
        )

    spec_path = Path(sys.argv[1])
    if not spec_path.exists():
        raise ScriptError(f"❌ File not found: {spec_path}")

    add_powershell_examples(spec_path)


def add_powershell_examples(spec_path: Path) -> None:
    """Add or replace the PowerShell example on every operation in the spec."""
    spec = load_spec(spec_path)
    if "paths" not in spec:
        raise ScriptError(f"❌ No 'paths' section found in {spec_path}")

    version_path = urlparse(server_url(spec, spec_path)).path.rstrip("/")
    for operation in operations(spec):
        add_example(operation, version_path)
    save_spec(spec_path, spec, code_presenter)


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


if __name__ == "__main__":
    sys.exit(run_script(main))
