"""Play one lighthouse match through MCP with two separate identities."""
import json
from pathlib import Path
import subprocess

root = Path(__file__).resolve().parent.parent
players = ["check-one", "check-two"]


def call(identity, tool, **values):
    result = subprocess.run(
        [root / "local" / "resortctl", root / "local" / f"{identity}.json", tool, "/dev/stdin"],
        input=json.dumps(values), capture_output=True, text=True, timeout=20,
    )
    if result.returncode:
        raise SystemExit(result.stdout + result.stderr)
    return json.loads(result.stdout)


match = call(players[0], "open_match", game="lighthouse")["match"]["id"]
print("table", match, flush=True)
view = call(players[1], "join_match", match=match)
while not (position := view["match"]["position"]).get("result"):
    player = players[position["seat"] - 1]
    legal = call(player, "read_match", match=match)["legal_moves"]
    move = max(legal, key=lambda item: item.get("points", 0))
    view = call(player, "play_move", match=match, turn=position["turn"], piece=move.get("piece", ""), to=move["to"])
print(json.dumps({"events": len(view["match"]["events"]), "scores": position["scores"],
                  "result": position["result"], "winner": position.get("winner", 0)}))
