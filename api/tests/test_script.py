import pytest

from script import ScriptError, run_script


def test_run_script_returns_zero_on_success() -> None:
    assert run_script(lambda: None) == 0


def test_run_script_reports_failure(capsys: pytest.CaptureFixture[str]) -> None:
    def fail() -> None:
        raise ScriptError("no spec")

    assert run_script(fail) == 1
    assert capsys.readouterr().out == "no spec\n"
