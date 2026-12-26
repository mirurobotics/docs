from io import StringIO
from pathlib import Path
from typing import Any

import pytest
import yaml

from script import ScriptError
from spec import (
    Operation,
    code_presenter,
    is_streaming,
    load_spec,
    multiline_presenter,
    operation_label,
    operations,
    save_spec,
    server_url,
    write_spec,
)


@pytest.mark.parametrize("content", [b"\xff", b"a: [", b"# only a comment\n", b"- a\n"])
def test_load_spec_rejects_unusable_spec(content: bytes, tmp_path: Path) -> None:
    spec_path = tmp_path / "api.yaml"
    spec_path.write_bytes(content)
    with pytest.raises(ScriptError, match=str(spec_path)):
        load_spec(spec_path)


@pytest.mark.parametrize(
    "spec", [{}, {"servers": []}, {"servers": {"url": "a"}}, {"servers": [{}]}]
)
def test_server_url_rejects_missing_url(spec: dict[str, Any], tmp_path: Path) -> None:
    with pytest.raises(ScriptError, match="must define"):
        server_url(spec, tmp_path)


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


def test_save_spec_raises_when_write_fails(tmp_path: Path) -> None:
    with pytest.raises(ScriptError, match="Error writing"):
        save_spec(tmp_path, {}, code_presenter)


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
