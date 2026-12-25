from pathlib import Path
from typing import Any, Final

import pytest
from conftest import MakeSpec, RunScript

from generate_event_pages import FieldType, main, mintlify_type

PAGE: Final = """\
---
title: "deployment.rolled_back"
description: "A deployment is live."
---

Sent once.

## Event data

<ResponseExample>
```json Example nocopy
{
  "object": "event",
  "id": 7,
  "type": "deployment.rolled_back",
  "occurred_at": "2026-01-01",
  "data": {
    "status": "deployed"
  }
}
```
</ResponseExample>

<ResponseField name="status" type="enum<string>" required>
  The status.

  May change.

  Available options: `a`, `b`
</ResponseField>

<ResponseField name="note" type="string">
  A note.
</ResponseField>
"""


def test_main_writes_a_page_per_event(
    tmp_path: Path, make_spec: MakeSpec, run_script: RunScript
) -> None:
    output_dir = tmp_path / "nested" / "events"
    run_script(main, [make_spec({"components": {"schemas": _schemas()}}), output_dir])
    pages = {page.name: page.read_text("utf-8") for page in output_dir.iterdir()}
    assert pages == {"deployment-rolled_back.mdx": PAGE}


@pytest.mark.parametrize(
    ("prop", "expected"),
    [
        ({"type": "string", "format": "date-time"}, FieldType("string<datetime>")),
        ({"type": "integer"}, FieldType("integer")),
        ({"$ref": "#/components/schemas/OtherEvent"}, FieldType("string")),
        ({"$ref": "other.yaml"}, FieldType("string")),
    ],
)
def test_mintlify_type(prop: dict[str, Any], expected: FieldType) -> None:
    assert mintlify_type(prop, _schemas()) == expected


def _schemas() -> dict[str, dict[str, Any]]:
    return {
        "Event": {"example": {"object": "event", "id": 7, "occurred_at": "2026-01-01"}},
        "DeploymentRolledBackEvent": {
            "x-summary": "A deployment is live.",
            "description": "Sent once.",
            "example": {"status": "deployed"},
            "required": ["status"],
            "properties": {
                "status": {"$ref": "#/components/schemas/Status"},
                "note": {"type": "string", "description": "A note."},
            },
        },
        "Status": {"description": "The status.\n\nMay change.", "enum": ["a", "b"]},
        "OtherEvent": {},
        "DeviceStatus": {},
    }


@pytest.mark.parametrize("spec", [[], {"components": {"schemas": {}}}])
def test_main_exits_on_unusable_spec(
    spec: object, tmp_path: Path, make_spec: MakeSpec, run_script: RunScript
) -> None:
    with pytest.raises(SystemExit) as exit_info:
        run_script(main, [make_spec(spec), tmp_path / "events"])
    assert exit_info.value.code == 1
