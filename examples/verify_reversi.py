"""Recompute an exported reversi match without using the Go rules."""
import json
import sys

RAYS = [(dx, dy) for dx in (-1, 0, 1) for dy in (-1, 0, 1) if (dx, dy) != (0, 0)]
NAMES = {(-1, 0): "west", (1, 0): "east", (0, -1): "north", (0, 1): "south",
         (-1, -1): "north-west", (1, -1): "north-east", (-1, 1): "south-west", (1, 1): "south-east"}


def captured(discs, spot, side):
    if spot in discs:
        return {}
    found = {}
    for dx, dy in RAYS:
        ray = [(spot[0] + dx * n, spot[1] + dy * n) for n in range(1, 8)]
        colours = "".join(discs.get(s, ".") for s in ray)
        run = len(colours) - len(colours.lstrip("W" if side == "B" else "B"))
        if run and colours[run:run + 1] == side:
            found[dx, dy] = ray[:run]
    return found


def moves(discs, side):
    return [s for s in ((x, y) for x in range(1, 9) for y in range(1, 9)) if captured(discs, s, side)]


def rows(discs):
    return ["".join(discs.get((x, y), ".") for x in range(1, 9)) for y in range(1, 9)]


match = json.load(open(sys.argv[1]))
discs = {(4, 4): "W", (5, 5): "W", (5, 4): "B", (4, 5): "B"}
side, passes, directions = "B", 0, set()
assert match["events"][0]["position"]["board"] == rows(discs)
for number, event in enumerate(match["events"][1:], 1):
    assert "BW"[event["seat"] - 1] == side, f"turn {number}: wrong side"
    move = event["move"]
    if not move.get("piece"):
        assert not moves(discs, side), f"turn {number}: pass was not forced"
        passes += 1
    else:
        spot = move["to"]["x"], move["to"]["y"]
        lines = captured(discs, spot, side)
        flips = {s for line in lines.values() for s in line}
        assert flips and flips == {(c["x"], c["y"]) for c in event["flipped"]}, f"turn {number}: flips differ"
        directions |= {NAMES[ray] for ray in lines}
        discs.update({s: side for s in flips | {spot}})
    position = event["position"]
    counts = [list(discs.values()).count(c) for c in "BW"]
    assert position["board"] == rows(discs) and position["scores"] == counts, f"turn {number}: position differs"
    side = "W" if side == "B" else "B"
    assert (not moves(discs, "B") and not moves(discs, "W")) == (position.get("result") == "score"), f"turn {number}: end differs"
final = match["position"]
assert final["result"] == "score"
assert final.get("winner", 0) == (counts[0] > counts[1]) + 2 * (counts[1] > counts[0])
starts = {item["seat"]: item["turn"] for item in final.get("timeouts", [])}
for number, event in enumerate(match["events"][1:], 1):
    assert event.get("auto", False) == (number >= starts.get(event["seat"], 1000)), f"turn {number}: timeout label differs"
print(json.dumps({"turns": len(match["events"]) - 1, "passes": passes, "directions": sorted(directions),
                  "scores": final["scores"], "result": final["result"], "winner": final.get("winner", 0), "timeouts": final.get("timeouts", [])}))
