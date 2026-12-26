import pytest

from script import ScriptError, exit_code


def test_exit_code_is_zero_on_success() -> None:
    assert exit_code(lambda: None) == 0


def test_exit_code_is_one_on_failure(capsys: pytest.CaptureFixture[str]) -> None:
    def fail() -> None:
        raise ScriptError("no spec")

    assert exit_code(fail) == 1
    assert capsys.readouterr().out == "no spec\n"
