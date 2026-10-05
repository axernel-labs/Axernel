#!/bin/sh
set -eu
sleep 300 &
printf 'ready\n'
wait
