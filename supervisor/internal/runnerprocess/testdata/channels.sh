#!/bin/sh
IFS= read -r request
printf 'event:%s\n' "$request"
printf 'audit:%s\n' "$TEST_VALUE" >&3
printf 'diagnostic\n' >&2
exit 7
