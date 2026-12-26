#!/usr/bin/env python3
"""Inject x-scopes as tables placed before any existing x-mint content for Mintlify."""

from __future__ import annotations

import sys
from pathlib import Path
from typing import Any

from output import write_line
from script import ScriptError, run_script
from spec import (
    Operation,
    load_spec,
    multiline_presenter,
    operation_label,
    operations,
    save_spec,
)


def main() -> None:
    if len(sys.argv) < 2:
        raise ScriptError("Usage: python3 inject_scopes.py <openapi-spec.yaml>")

    spec_path = Path(sys.argv[1])
    if not spec_path.exists():
        raise ScriptError(f"File not found: {spec_path}")

    inject_scopes(spec_path)


def inject_scopes(spec_path: Path) -> None:
    """Transform x-scopes into x-mint content scope tables."""
    spec = load_spec(spec_path)
    if "paths" not in spec:
        write_line(f"No 'paths' section found in {spec_path}")
        return

    modified = False
    for operation in operations(spec):
        modified |= inject_operation_scopes(operation)

    if modified:
        save_spec(spec_path, spec, multiline_presenter)
    else:
        write_line(f"No changes needed for {spec_path}")


def inject_operation_scopes(operation: Operation) -> bool:
    body = operation.body
    scopes = body.get("x-scopes")
    if not scopes:
        if "x-scopes" in body:
            del body["x-scopes"]
            return True
        return False

    table = scope_table(scopes)
    x_mint = body.get("x-mint", {})
    if not isinstance(x_mint, dict):
        x_mint = {}
    existing_content = x_mint.get("content", "")
    del body["x-scopes"]
    if table in existing_content:
        return True

    if existing_content.strip():
        new_content = table + "\n\n" + existing_content
    else:
        new_content = table + "\n"
    x_mint["content"] = new_content
    body["x-mint"] = x_mint

    op_id = body.get("operationId", operation_label(operation))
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


if __name__ == "__main__":
    sys.exit(run_script(main))
