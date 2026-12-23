#!/bin/sh
# with.sh <residents> <sky> <seconds> <command...>: runs a check against a stand-in server of its own; PORT is a free one.
count=$1 sky=$2 limit=$3; shift 3
cd "$(dirname "$0")" || exit 1
PORT=$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])'); export PORT
REQUESTS=$(mktemp); export REQUESTS
node ../sim/serve.mjs "$PORT" "$count" "$sky" > /dev/null 2>&1 &
server=$!
trap 'kill $server 2>/dev/null' EXIT
sleep 1
perl -e 'alarm shift; exec @ARGV' "$limit" "$@"
