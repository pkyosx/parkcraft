"""Let players run out of time at one real table of each game (about ten minutes).

Lighthouse: check-one stops after its first move. Reversi: check-two stops after
three moves. Hearts: nobody acts at all.
"""
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime
import json
from pathlib import Path
import subprocess
import time

root = Path(__file__).resolve().parent.parent


def call(identity, tool, **values):
    result = subprocess.run(
        [root / "local" / "resortctl", root / "local" / f"{identity}.json", tool, "/dev/stdin"],
        input=json.dumps(values), capture_output=True, text=True, timeout=20,
    )
    if result.returncode:
        raise SystemExit(result.stdout + result.stderr)
    return json.loads(result.stdout)


def run(game, seats, limits):
    players = [f"check-{seat}" for seat in ("one", "two", "three", "four")[:seats]]
    match = call(players[0], "open_match", game=game)["match"]["id"]
    for player in players[1:]:
        call(player, "join_match", match=match)
    moves = [0] * seats
    while not (position := call(players[0], "read_match", match=match)["match"]["position"]).get("result"):
        seat = position["seat"]
        if not seat or moves[seat - 1] >= limits[seat - 1]:
            time.sleep(1)
            continue
        view = call(players[seat - 1], "read_match", match=match)
        if view["match"]["position"]["turn"] == position["turn"]:
            move = view["legal_moves"][0]
            call(players[seat - 1], "play_move", match=match, turn=position["turn"], piece=move.get("piece", ""), to=move["to"])
            moves[seat - 1] += 1
    record = call(players[0], "read_match", match=match, replay=True)["match"]
    at = [datetime.fromisoformat(record[key]) if key == "started_at" else datetime.fromisoformat(record[key][-1]["at"]) for key in ("started_at", "events")]
    return {"game": game, "table": match, "seconds": (at[1] - at[0]).total_seconds(), "steps": len(record["events"]) - 1,
            "auto": sum(event.get("auto", False) for event in record["events"]), "timeouts": position["timeouts"],
            "scores": position["scores"], "winner": position.get("winners", position.get("winner", 0))}


tables = [("lighthouse", 2, [1, 99]), ("reversi", 2, [99, 3]), ("hearts", 4, [0] * 4)]
with ThreadPoolExecutor() as pool:
    for job in [pool.submit(run, *table) for table in tables]:
        print(json.dumps(job.result()), flush=True)
