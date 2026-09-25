#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
uv run --no-dev --group build pyinstaller \
  --noconfirm \
  --clean \
  --onefile \
  --name axernel-strands-runner \
  --copy-metadata axernel-strands-runner \
  --copy-metadata strands-agents \
  --copy-metadata strands-harness \
  src/axernel_strands_runner/__main__.py
