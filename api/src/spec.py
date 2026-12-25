from __future__ import annotations

import sys
from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path
from typing import Any, Final

import yaml

from output import write_line

METHODS: Final = ("get", "post", "put", "patch", "delete", "head", "options")
STR_TAG: Final = "tag:yaml.org,2002:str"


def load_spec(spec_path: Path) -> dict[str, Any]:
    try:
        spec = read_spec(spec_path)
    except (OSError, ValueError, yaml.YAMLError) as err:
        write_line(f"❌ Error reading {spec_path}: {err}")
        sys.exit(1)

    if not isinstance(spec, dict):
        write_line(f"❌ {spec_path} does not contain an OpenAPI spec")
        sys.exit(1)
    return spec


def read_spec(spec_path: Path) -> object:
    with spec_path.open(encoding="utf-8") as file:
        spec: object = yaml.safe_load(file)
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


@dataclass(frozen=True)
class Operation:
    path: str
    method: str
    body: dict[str, Any]


def operations(spec: dict[str, Any]) -> list[Operation]:
    return [
        Operation(path, method, operation)
        for path, path_item in spec["paths"].items()
        if isinstance(path_item, dict)
        for method, operation in path_item.items()
        if method in METHODS and isinstance(operation, dict)
    ]


def operation_label(operation: Operation) -> str:
    return f"{operation.method.upper()} {operation.path}"


def is_streaming(operation: Operation) -> bool:
    """Return True if the operation produces a text/event-stream response."""
    for resp in operation.body.get("responses", {}).values():
        content = resp.get("content", {}) if isinstance(resp, dict) else {}
        if "text/event-stream" in content:
            return True
    return False


def save_spec(
    spec_path: Path,
    spec: dict[str, Any],
    presenter: Callable[[yaml.Dumper, str], yaml.ScalarNode],
) -> None:
    try:
        write_spec(spec_path, spec, presenter)
    except (OSError, yaml.YAMLError) as err:
        write_line(f"❌ Error writing {spec_path}: {err}")
        sys.exit(1)
    write_line(f"\n✅ Updated file: {spec_path}")


def write_spec(
    spec_path: Path,
    spec: dict[str, Any],
    presenter: Callable[[yaml.Dumper, str], yaml.ScalarNode],
) -> None:
    class SpecDumper(yaml.Dumper):
        pass

    SpecDumper.add_representer(str, presenter)
    with spec_path.open("w", encoding="utf-8") as file:
        yaml.dump(
            spec,
            file,
            Dumper=SpecDumper,
            default_flow_style=False,
            sort_keys=False,
            allow_unicode=True,
        )


def code_presenter(dumper: yaml.Dumper, data: str) -> yaml.ScalarNode:
    if "\n" in data or "\\" in data:
        return dumper.represent_scalar(STR_TAG, data, style="|")
    return dumper.represent_scalar(STR_TAG, data)


def multiline_presenter(dumper: yaml.Dumper, data: str) -> yaml.ScalarNode:
    if "\n" in data:
        return dumper.represent_scalar(STR_TAG, data, style="|")
    return dumper.represent_scalar(STR_TAG, data)
