#!/usr/bin/env python3
"""Add Unix socket curl examples to device API endpoints; the socket is Linux-only."""

from __future__ import annotations

import sys
from pathlib import Path
from typing import Any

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


def main() -> None:
    if len(sys.argv) < 2:
        raise ScriptError(
            "Usage: python3 add_unix_socket_curl.py <device-api-spec.yaml>"
        )

    spec_path = Path(sys.argv[1])

    if not spec_path.exists():
        raise ScriptError(f"❌ File not found: {spec_path}")

    if spec_path.stat().st_size == 0:
        write_line(f"⚠️  File is empty: {spec_path}")
        write_line(
            "   Skipping curl example addition. File may need to be downloaded first."
        )
        return

    add_curl_examples_to_spec(spec_path)


def add_curl_examples_to_spec(spec_path: Path) -> None:
    """Add Unix socket curl examples to all endpoints in the spec."""
    spec = load_spec(spec_path)
    if "paths" not in spec:
        write_line(f"⚠️  No 'paths' section found in {spec_path}")
        return

    base_url = server_url(spec, spec_path)
    spec_operations = operations(spec)
    for operation in spec_operations:
        add_curl_example(operation, base_url)

    if spec_operations:
        save_spec(spec_path, spec, code_presenter)
    else:
        write_line(f"ℹ️  No changes needed for {spec_path}")  # noqa: RUF001


def add_curl_example(operation: Operation, base_url: str) -> None:
    code_samples = operation.body.get("x-codeSamples")
    if not isinstance(code_samples, list):
        code_samples = []
        operation.body["x-codeSamples"] = code_samples

    streaming = is_streaming(operation)
    curl_cmd = build_curl_command(
        operation.path, operation.method, base_url, streaming=streaming
    )
    curl_index = find_curl_index(code_samples)
    curl_example = {"lang": "curl", "label": "curl (Linux)", "source": curl_cmd}

    if curl_index is not None:
        code_samples[curl_index] = curl_example
        write_line(f"✅ Updated curl example for {operation_label(operation)}")
    else:
        code_samples.insert(0, curl_example)
        write_line(f"✅ Added curl example to {operation_label(operation)}")


def build_curl_command(
    path: str, method: str, base_url: str, *, streaming: bool = False
) -> str:
    """Build a curl command using Unix socket with explicit flags."""
    full_url = f"{base_url}{path}"
    method_flag = method.upper()

    parts = ["curl"]
    if streaming:
        parts.append("--no-buffer")
    parts.append("--unix-socket /run/miru/miru.sock")
    parts.append(f"--request {method_flag}")
    parts.append(f"--url {full_url}")

    return " \\\n  ".join(parts)


def find_curl_index(code_samples: list[Any]) -> int | None:
    for index, sample in enumerate(code_samples):
        if isinstance(sample, dict) and sample.get("lang", "").lower() == "curl":
            return index
    return None


if __name__ == "__main__":
    sys.exit(run_script(main))
