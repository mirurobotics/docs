#!/usr/bin/env python3
"""Generate Mintlify MDX pages for SSE event types from an OpenAPI spec."""

from __future__ import annotations

import json
import re
import sys
from dataclasses import dataclass
from pathlib import Path
from typing import Any

from output import write_line
from spec import read_spec


def main() -> None:
    if len(sys.argv) != 3:
        write_line("Usage: python3 generate_event_pages.py <spec.yaml> <output-dir>")
        sys.exit(1)

    spec_path = Path(sys.argv[1])
    output_dir = Path(sys.argv[2])

    if not spec_path.exists():
        write_line(f"❌ OpenAPI spec not found: {spec_path}")
        sys.exit(1)

    spec = read_spec(spec_path)
    if not isinstance(spec, dict):
        write_line(f"❌ {spec_path} does not contain an OpenAPI spec")
        sys.exit(1)

    schemas = spec.get("components", {}).get("schemas", {})
    output_dir.mkdir(parents=True, exist_ok=True)

    for event in discover_events(schemas):
        write_page(event, schemas, output_dir)


@dataclass(frozen=True)
class EventPage:
    event_type: str
    slug: str
    summary: str
    description: str
    example: dict[str, Any]
    schema: dict[str, Any]


def discover_events(schemas: dict[str, dict[str, Any]]) -> list[EventPage]:
    """Discover event data schemas from the spec."""
    envelope = schemas.get("Event")
    if envelope is None:
        write_line("❌ Event envelope schema not found in spec")
        sys.exit(1)

    envelope_example = envelope.get("example", {})
    pages = [
        event_page(name, schema, envelope_example) for name, schema in schemas.items()
    ]
    return [page for page in pages if page is not None]


def event_page(
    name: str, schema: dict[str, Any], envelope_example: dict[str, Any]
) -> EventPage | None:
    if name == "Event" or not name.endswith("Event"):
        return None

    event_type = schema_name_to_event_type(name)
    if not event_type:
        return None

    example = {
        "object": envelope_example.get("object", "event"),
        "id": envelope_example.get("id", 1),
        "type": event_type,
        "occurred_at": envelope_example.get("occurred_at", ""),
        "data": schema.get("example", {}),
    }
    return EventPage(
        event_type=event_type,
        slug=event_type.replace(".", "-"),
        summary=schema.get("x-summary", ""),
        description=schema.get("description", ""),
        example=example,
        schema=schema,
    )


def schema_name_to_event_type(name: str) -> str | None:
    """Derive e.g. deployment.deployed from DeploymentDeployedEvent."""
    stem = name.removesuffix("Event")
    words = re.findall(r"[A-Z][a-z]+", stem)
    if len(words) < 2:
        return None
    resource = words[0].lower()
    action = "_".join(word.lower() for word in words[1:])
    return f"{resource}.{action}"


def write_page(
    event: EventPage, schemas: dict[str, dict[str, Any]], output_dir: Path
) -> None:
    out_file = output_dir / f"{event.slug}.mdx"
    out_file.write_text(build_mdx(event, schemas), encoding="utf-8")
    write_line(f"✅ Generated {out_file}")


def build_mdx(event: EventPage, schemas: dict[str, dict[str, Any]]) -> str:
    """Build the full MDX string for one event page."""
    required_fields = set(event.schema.get("required", []))
    lines = [
        "---",
        f'title: "{event.event_type}"',
        f'description: "{event.summary}"',
        "---",
        "",
        event.description,
        "",
        "## Event data",
        "",
        "<ResponseExample>",
        "```json Example nocopy",
        json.dumps(event.example, indent=2),
        "```",
        "</ResponseExample>",
    ]
    for field_name, prop in event.schema.get("properties", {}).items():
        lines.append("")
        lines.extend(response_field(field_name, prop, required_fields, schemas))
    lines.append("")
    return "\n".join(lines)


def response_field(
    field_name: str,
    prop: dict[str, Any],
    required_fields: set[str],
    schemas: dict[str, dict[str, Any]],
) -> list[str]:
    field_type = mintlify_type(prop, schemas)
    req = " required" if field_name in required_fields else ""
    lines = [f'<ResponseField name="{field_name}" type="{field_type.name}"{req}>']
    if field_type.enum_values is not None:
        lines.extend(enum_lines(field_type.enum_desc, field_type.enum_values))
    else:
        desc_text = prop.get("description", "")
        lines.append(f"  {desc_text}")
    lines.append("</ResponseField>")
    return lines


@dataclass(frozen=True)
class FieldType:
    name: str
    enum_desc: str = ""
    enum_values: list[Any] | None = None


def mintlify_type(
    prop: dict[str, Any], schemas: dict[str, dict[str, Any]]
) -> FieldType:
    """Determine the Mintlify type string and optional enum metadata for a property."""
    if "$ref" in prop:
        ref_schema = resolve_ref(schemas, prop["$ref"])
        if ref_schema and "enum" in ref_schema:
            desc_raw = ref_schema.get("description", "").strip()
            return FieldType("enum<string>", desc_raw, ref_schema["enum"])
    fmt = prop.get("format", "")
    if prop.get("type") == "string" and fmt == "date-time":
        return FieldType("string<datetime>")
    if prop.get("type") == "string":
        return FieldType("string")
    return FieldType(prop.get("type", "string"))


def resolve_ref(
    schemas: dict[str, dict[str, Any]], ref_str: str
) -> dict[str, Any] | None:
    """Resolve a $ref string like '#/components/schemas/Foo' to the schema dict."""
    parts = ref_str.strip("#/").split("/")
    if len(parts) == 3 and parts[0] == "components" and parts[1] == "schemas":
        return schemas.get(parts[2])
    return None


def enum_lines(enum_desc: str, enum_values: list[Any]) -> list[str]:
    indented_desc = "\n".join(
        f"  {line}" if line.strip() else "" for line in enum_desc.split("\n")
    )
    options_str = ", ".join(f"`{value}`" for value in enum_values)
    return [indented_desc, "", f"  Available options: {options_str}"]


if __name__ == "__main__":
    main()
