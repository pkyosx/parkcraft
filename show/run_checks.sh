#!/bin/bash
# Runs checks side by side, each with its own feed. A job is "NAME PORT STEP TABLES(+ between) SCRIPT ENGINE [ARGS after the port]".
cd "$(dirname "$0")"
mkdir -p logs shots
for job in "$@"; do
  read -r name port step tables script eng extra <<< "$job"
  (
    python3 serve.py "$port" "$step" 0 ${tables//+/ } >/dev/null 2>&1 & feed=$!
    trap 'kill $feed 2>/dev/null' EXIT
    sleep 1.5
    perl -e 'alarm 110; exec @ARGV' uv run --no-project --with playwright==1.61.0 python "checks/$script" "$eng" "$port" $extra > "logs/$name.log" 2>&1
    echo "exit $?" >> "logs/$name.log"
  ) &
done
wait
for job in "$@"; do n=${job%% *}; echo "== $n"; tail -n 12 "logs/$n.log" | cut -c1-600; done
