"""Play one side of a reversi match through MCP, seeing only the text position."""
import argparse
import json
from pathlib import Path
import subprocess
import time

root = Path(__file__).resolve().parent.parent
CORNERS = {(1, 1), (1, 8), (8, 1), (8, 8)}


def call(credential, tool, payload=None):
    result = subprocess.run(
        [root / "local" / "resortctl", credential, tool, "/dev/stdin"],
        input=json.dumps(payload or {}), capture_output=True, text=True,
    )
    if result.returncode:
        raise SystemExit(result.stdout + result.stderr)
    return json.loads(result.stdout)


def score(move, style):
    x, y = move["to"]["x"], move["to"]["y"]
    if (x, y) in CORNERS:
        return 100
    if min(x, 9 - x) == 2 and min(y, 9 - y) == 2:
        return -100
    flips = move["flips"]
    return flips if style == "greedy" else -flips


parser = argparse.ArgumentParser()
parser.add_argument("credential")
parser.add_argument("role", choices=["open", "join"])
parser.add_argument("--style", choices=["greedy", "quiet"], default="greedy")
args = parser.parse_args()

if args.role == "open":
    view = call(args.credential, "open_match", {"game": "reversi"})
else:
    waiting = []
    while not waiting:
        lobby = call(args.credential, "list_games")
        waiting = [m for m in lobby["matches"] if m["game"] == "reversi" and not m["players"][1]]
        time.sleep(0.2)
    view = call(args.credential, "join_match", {"match": waiting[0]["id"]})

table, seat = view["match"]["id"], view["you"]
print(f"table {table}, seat {seat}", flush=True)
while not (position := view["match"]["position"]).get("result"):
    if position["seat"] != seat:
        time.sleep(0.2)
        view = call(args.credential, "read_match", {"match": table})
        continue
    move = max(view["legal_moves"], key=lambda m: score(m, args.style) if m.get("piece") else 0)
    print(position["turn"], move.get("piece", "pass"), move["to"], flush=True)
    view = call(args.credential, "play_move", {
        "match": table, "turn": position["turn"], "piece": move.get("piece", ""), "to": move["to"],
    })
print(json.dumps({key: position.get(key) for key in ("result", "winner", "scores", "clock_ms")}))
