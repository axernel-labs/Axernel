# /// script
# requires-python = ">=3.11"
# dependencies = ["packaging==26.4"]
# ///

import json
import re
import sys
import tomllib
from pathlib import Path

from packaging.version import Version


def read_version(path: Path, sdk: str) -> str:
    contents = path.read_text()

    if sdk == "python":
        return tomllib.loads(contents)["project"]["version"]

    return json.loads(contents)["version"]


def validate_version(sdk: str, previous: str, current: str) -> None:
    if current == previous:
        return

    number = r"(?:0|[1-9][0-9]*)"
    release = rf"{number}\.{number}\.{number}"
    candidate = r"rc[1-9][0-9]*" if sdk == "python" else r"-rc\.[1-9][0-9]*"

    if not re.fullmatch(rf"{release}({candidate})?", current):
        sys.exit(f"Invalid {sdk} SDK version: {current}")

    if Version(current) <= Version(previous):
        sys.exit(f"{sdk} SDK version {current} must be newer than {previous}")

    print(current)


def main() -> None:
    sdk, previous_file = sys.argv[1:]

    manifests = {
        "python": Path("sdk/python/pyproject.toml"),
        "typescript": Path("sdk/typescript/package.json"),
    }

    previous = read_version(Path(previous_file), sdk)
    current = read_version(manifests[sdk], sdk)

    validate_version(sdk, previous, current)


if __name__ == "__main__":
    main()
