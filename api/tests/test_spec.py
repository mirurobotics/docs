from io import StringIO
from pathlib import Path
from typing import Any

import pytest
import yaml

from spec import (
    Operation,
    code_presenter,
    is_streaming,
    multiline_presenter,
    operation_label,
    operations,
    write_spec,
)


def test_operations_lists_only_http_methods() -> None:
    methods = ["get", "post", "put", "patch", "delete", "head", "options"]
    item: dict[str, Any] = {
        "x-meta": {},
        "parameters": [],
        **{method: {} for method in methods},
    }
    spec = {"paths": {"/device": item, "/empty": {"get": None}, "/broken": None}}
    assert operations(spec) == [Operation("/device", name, {}) for name in methods]


def test_operation_label() -> None:
    assert operation_label(Operation("/device", "get", {})) == "GET /device"


@pytest.mark.parametrize(
    ("body", "expected"),
    [
        ({}, False),
        ({"responses": {"200": None}}, False),
        ({"responses": {"200": {"content": {"application/json": {}}}}}, False),
        ({"responses": {"200": {"content": {"text/event-stream": {}}}}}, True),
    ],
)
def test_is_streaming(body: dict[str, Any], *, expected: bool) -> None:
    assert is_streaming(Operation("/events", "get", body)) is expected


def test_write_spec_keeps_key_order_and_unicode(tmp_path: Path) -> None:
    spec = {"title": "Müller", "body": "a\nb\n"}
    for presenter in (code_presenter, multiline_presenter):
        write_spec(tmp_path / "api.yaml", spec, presenter)
        written = (tmp_path / "api.yaml").read_text("utf-8")
        assert written == "title: Müller\nbody: |\n  a\n  b\n"


def test_presenters_pick_block_style() -> None:
    dumper = yaml.Dumper(StringIO())
    for presenter, backslash in ((code_presenter, "|"), (multiline_presenter, None)):
        styles = [presenter(dumper, text).style for text in ("a", "a\nb", "a\\b")]
        assert styles == [None, "|", backslash]
