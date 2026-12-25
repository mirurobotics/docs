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
    read_spec,
    write_spec,
)


def test_operations_lists_only_http_methods() -> None:
    get = {"operationId": "getDevice"}
    spec: dict[str, Any] = {
        "paths": {
            "/device": {"parameters": [], "get": get, "post": None},
            "/broken": None,
        }
    }
    assert operations(spec) == [Operation("/device", "get", get)]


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


def test_write_spec_round_trips(tmp_path: Path) -> None:
    spec = {"title": "Müller", "source": "curl \\\n  --url x", "path": "a\\b"}
    for presenter in (code_presenter, multiline_presenter):
        write_spec(tmp_path / "api.yaml", spec, presenter)
        assert read_spec(tmp_path / "api.yaml") == spec


def test_code_presenter_blocks_backslashes() -> None:
    dumper = yaml.Dumper(StringIO())
    styles = [code_presenter(dumper, text).style for text in ("a", "a\nb", "a\\b")]
    assert styles == [None, "|", "|"]


def test_multiline_presenter_blocks_only_newlines() -> None:
    dumper = yaml.Dumper(StringIO())
    styles = [multiline_presenter(dumper, text).style for text in ("a", "a\nb", "a\\b")]
    assert styles == [None, "|", None]
