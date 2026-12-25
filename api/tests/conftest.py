import sys
from collections.abc import Callable
from pathlib import Path
from typing import Any

import pytest
import yaml

type WriteSpec = Callable[[object], Path]
type RunScript = Callable[[Callable[[], None], list[object]], None]


@pytest.fixture
def write_spec(tmp_path: Path) -> WriteSpec:
    def write(spec: object) -> Path:
        spec_path = tmp_path / "api.yaml"
        spec_path.write_text(yaml.safe_dump(spec, sort_keys=False), encoding="utf-8")
        return spec_path

    return write


@pytest.fixture
def run_script(monkeypatch: pytest.MonkeyPatch) -> RunScript:
    def run(main: Callable[[], None], args: list[object]) -> None:
        monkeypatch.setattr(sys, "argv", ["script.py", *map(str, args)])
        main()

    return run


@pytest.fixture
def device_spec() -> dict[str, Any]:
    streaming: dict[str, Any] = {"200": {"content": {"text/event-stream": {}}}}
    return {
        "servers": [{"url": "http://localhost/v0.3"}],
        "paths": {
            "/device": {"post": {"operationId": "createDevice"}},
            "/events": {"get": {"responses": streaming}},
        },
    }
