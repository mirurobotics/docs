#!/usr/bin/env python3
"""Inject x-scopes into x-mint content tables for Mintlify rendering."""

from __future__ import annotations

import sys
from pathlib import Path
from typing import Any, Final

import yaml

from output import write_line

METHODS: Final = ("get", "post", "put", "patch", "delete", "head", "options")


def main() -> None:
    if len(sys.argv) < 2:
        write_line("Usage: python3 inject_scopes.py <openapi-spec.yaml>")
        sys.exit(1)

    spec_path = Path(sys.argv[1])
    if not spec_path.exists():
        write_line(f"File not found: {spec_path}")
        sys.exit(1)

    inject_scopes(spec_path)


def inject_scopes(spec_path: Path) -> None:
    """Transform x-scopes into x-mint content scope tables."""
    with spec_path.open(encoding="utf-8") as file:
        spec = yaml.safe_load(file)

    if not isinstance(spec, dict) or "paths" not in spec:
        write_line(f"No 'paths' section found in {spec_path}")
        return

    modified = False
    for path, path_item in spec["paths"].items():
        if isinstance(path_item, dict):
            modified |= inject_path_scopes(path, path_item)

    if modified:
        write_spec(spec_path, spec)
    else:
        write_line(f"No changes needed for {spec_path}")


def inject_path_scopes(path: str, path_item: dict[str, Any]) -> bool:
    modified = False
    for method, operation in path_item.items():
        if method in METHODS and isinstance(operation, dict):
            modified |= inject_operation_scopes(path, method, operation)
    return modified


def inject_operation_scopes(path: str, method: str, operation: dict[str, Any]) -> bool:
    scopes = operation.get("x-scopes")
    if not scopes:
        if "x-scopes" in operation:
            del operation["x-scopes"]
            return True
        return False

    table = scope_table(scopes)
    x_mint = operation.get("x-mint", {})
    if not isinstance(x_mint, dict):
        x_mint = {}
    existing_content = x_mint.get("content", "")
    del operation["x-scopes"]
    if table in existing_content:
        return True

    if existing_content.strip():
        new_content = table + "\n\n" + existing_content
    else:
        new_content = table + "\n"
    x_mint["content"] = new_content
    operation["x-mint"] = x_mint

    op_id = operation.get("operationId", f"{method.upper()} {path}")
    write_line(f"Injected scope for {op_id}")
    return True


def scope_table(scopes: list[dict[str, Any]]) -> str:
    rows: list[str] = []
    for scope in scopes:
        slug = scope["slug"]
        required = scope.get("required", False)
        req_text = "Yes" if required else scope.get("condition", "No")
        rows.append(f"| `{slug}` | {req_text} |")
    return "| Scope | Required |\n|-------|----------|\n" + "\n".join(rows)


def write_spec(spec_path: Path, spec: dict[str, Any]) -> None:
    yaml.add_representer(str, str_presenter)
    with spec_path.open("w", encoding="utf-8") as file:
        yaml.dump(
            spec, file, default_flow_style=False, sort_keys=False, allow_unicode=True
        )
    write_line(f"Updated file: {spec_path}")


def str_presenter(dumper: yaml.Dumper, data: str) -> yaml.ScalarNode:
    if "\n" in data:
        return dumper.represent_scalar("tag:yaml.org,2002:str", data, style="|")
    return dumper.represent_scalar("tag:yaml.org,2002:str", data)


if __name__ == "__main__":
    main()
