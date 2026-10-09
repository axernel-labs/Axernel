#!/bin/sh
set -eu
test "$(id -u)" = 10001
test "$(id -g)" = 10001
test "$(id -G)" = 10001
grep -Eq '^NoNewPrivs:[[:space:]]+1$' /proc/self/status
grep -Eq '^CapBnd:[[:space:]]+0000000000000000$' /proc/self/status
test ! -r "$PRIVATE_DIRECTORY"
test ! -x "$PRIVATE_DIRECTORY"
test ! -w /axernel/bin
touch "$WORKSPACE/created"
printf 'permissions verified\n'
