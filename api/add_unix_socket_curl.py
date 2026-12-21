#!/usr/bin/env python3
"""Add Unix socket curl examples to device API endpoints."""

from __future__ import annotations

import sys
from pathlib import Path
from typing import Any, Final

import yaml

from output import write_line

METHODS: Final = ("get", "post", "put", "patch", "delete", "head", "options")


def main() -> None:
    if len(sys.argv) < 2:
        write_line("Usage: python3 add_unix_socket_curl.py <device-api-spec.yaml>")
        sys.exit(1)

    spec_path = Path(sys.argv[1])

    if not spec_path.exists():
        write_line(f"❌ File not found: {spec_path}")
        sys.exit(1)

    if spec_path.stat().st_size == 0:
        write_line(f"⚠️  File is empty: {spec_path}")
        write_line(
            "   Skipping curl example addition. File may need to be downloaded first."
        )
        sys.exit(0)

    add_curl_examples_to_spec(spec_path)


def add_curl_examples_to_spec(spec_path: Path) -> None:
    """Add Unix socket curl examples to all endpoints in the spec."""
    spec = load_spec(spec_path)
    if "paths" not in spec:
        write_line(f"⚠️  No 'paths' section found in {spec_path}")
        return

    base_url = server_url(spec, spec_path)
    modified = False
    for path, path_item in spec["paths"].items():
        if isinstance(path_item, dict):
            modified |= add_path_examples(path, path_item, base_url)

    if modified:
        write_spec(spec_path, spec)
    else:
        write_line(f"ℹ️  No changes needed for {spec_path}")


def load_spec(spec_path: Path) -> dict[str, Any]:
    try:
        with spec_path.open(encoding="utf-8") as file:
            spec = yaml.safe_load(file)
    except yaml.YAMLError as err:
        write_line(f"❌ Error parsing YAML: {err}")
        sys.exit(1)
    except (OSError, ValueError) as err:
        write_line(f"❌ Error reading file: {err}")
        sys.exit(1)

    if spec is None:
        write_line(f"❌ YAML file is empty or invalid: {spec_path}")
        sys.exit(1)

    if not isinstance(spec, dict):
        write_line(f"❌ YAML file does not contain a valid OpenAPI spec: {spec_path}")
        sys.exit(1)
    return spec


def server_url(spec: dict[str, Any], spec_path: Path) -> str:
    servers = spec.get("servers", [])
    if not servers or not isinstance(servers, list) or "url" not in servers[0]:
        write_line(f"❌ No 'servers' section with a 'url' found in {spec_path}")
        write_line(
            "   The spec must define servers[0].url (e.g. http://localhost/v0.2)"
        )
        sys.exit(1)
    url: str = servers[0]["url"]
    return url


def add_path_examples(path: str, path_item: dict[str, Any], base_url: str) -> bool:
    modified = False
    for method, operation in path_item.items():
        if method in METHODS and isinstance(operation, dict):
            add_curl_example(path, method, operation, base_url)
            modified = True
    return modified


def add_curl_example(
    path: str, method: str, operation: dict[str, Any], base_url: str
) -> None:
    code_samples = operation.get("x-codeSamples")
    if not isinstance(code_samples, list):
        code_samples = []
        operation["x-codeSamples"] = code_samples

    streaming = is_streaming_operation(operation)
    curl_cmd = build_curl_command(path, method, base_url, streaming=streaming)
    curl_index = find_curl_index(code_samples)
    curl_example = {"lang": "curl", "label": "curl (Linux)", "source": curl_cmd}

    if curl_index is not None:
        code_samples[curl_index] = curl_example
        write_line(f"✅ Updated curl example for {method.upper()} {path}")
    else:
        code_samples.insert(0, curl_example)
        write_line(f"✅ Added curl example to {method.upper()} {path}")


def is_streaming_operation(operation: dict[str, Any]) -> bool:
    """Return True if the operation produces a text/event-stream response."""
    responses = operation.get("responses", {})
    for resp in responses.values():
        content = resp.get("content", {}) if isinstance(resp, dict) else {}
        if "text/event-stream" in content:
            return True
    return False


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


def write_spec(spec_path: Path, spec: dict[str, Any]) -> None:
    try:
        yaml.add_representer(str, str_presenter)
        with spec_path.open("w", encoding="utf-8") as file:
            yaml.dump(
                spec,
                file,
                default_flow_style=False,
                sort_keys=False,
                allow_unicode=True,
            )
        write_line(f"\n✅ Updated file: {spec_path}")
    except (OSError, yaml.YAMLError) as err:
        write_line(f"❌ Error writing file: {err}")
        sys.exit(1)


def str_presenter(dumper: yaml.Dumper, data: str) -> yaml.ScalarNode:
    if "\n" in data or "\\" in data:
        return dumper.represent_scalar("tag:yaml.org,2002:str", data, style="|")
    return dumper.represent_scalar("tag:yaml.org,2002:str", data)


if __name__ == "__main__":
    main()
