#!/bin/sh
# go.sh <pattern>: compiles the server tests once, then runs the matching ones in three parts at the same time.
cd "$(dirname "$0")/../../server" || exit 1
bin=$(mktemp -d)/server.test
go test -c -p 2 -o "$bin" . || exit 1
"$bin" -test.list "$1" | grep '^Test' > "$bin.names"
for part in 0 1 2; do
  names=$(awk -v p=$part 'NR % 3 == p' "$bin.names" | paste -sd'|' -)
  [ -z "$names" ] || { GOMAXPROCS=2 perl -e 'alarm 110; exec @ARGV' "$bin" -test.run "^($names)\$" > "$bin.$part" 2>&1 || { echo "FAILED part $part"; touch "$bin.failed"; }; } &
done
wait
echo "$(wc -l < "$bin.names") tests"; tail -n 3 "$bin".[012]
[ ! -e "$bin.failed" ]
