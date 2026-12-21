from __future__ import annotations

from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path
from typing import Any, Final

import yaml

METHODS: Final = ("get", "post", "put", "patch", "delete", "head", "options")
STR_TAG: Final = "tag:yaml.org,2002:str"


def read_spec(spec_path: Path) -> object:
    with spec_path.open(encoding="utf-8") as file:
        spec: object = yaml.safe_load(file)
    return spec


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
