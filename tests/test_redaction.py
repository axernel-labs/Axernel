"""Known credentials must never enter process records."""

from pydantic import JsonValue

from axernel_strands_runner.redaction import SecretRedactor


def test_replaces_longer_secret_first_in_text_and_nested_tool_values() -> None:
    redact = SecretRedactor(["short", "short-suffix", ""])

    assert redact.text("Bearer short-suffix, then short") == "Bearer [REDACTED], then [REDACTED]"
    assert redact.json({"short": ["short-suffix", {"token": "short"}]}) == {
        "[REDACTED]": ["[REDACTED]", {"token": "[REDACTED]"}]
    }


def test_does_not_change_unrelated_data() -> None:
    redact = SecretRedactor(["secret"])
    value: JsonValue = {"status": True, "count": 2, "nothing": None}
    assert redact.json(value) == value
