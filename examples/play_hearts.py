"""Play one full hand of hearts through MCP with four separate identities.

After every action the script reads the table as each player, as an unseated
identity and through the public API, and stops if a card shows up for someone
who should not know it.
"""
import argparse
import json
from pathlib import Path
import random
import re
import subprocess
import tempfile
import time
from urllib.request import urlopen

root = Path(__file__).resolve().parent.parent
origin = json.loads((root / "local" / "check-one.json").read_text())["url"].removesuffix("/mcp")
card_name = re.compile(r'"((?:10|[2-9JQKA])[CDSH])"')

parser = argparse.ArgumentParser()
parser.add_argument("--group", choices=["player", "check"], default="check")
parser.add_argument("--pause", type=float, default=0, help="seconds between plays, for watching live")
parser.add_argument("--stop-after", type=int, default=52, help="leave the table after this many plays")
args = parser.parse_args()
players = [f"{args.group}-{seat}" for seat in ("one", "two", "three", "four")]
spectator = "player-one" if args.group == "check" else "check-one"


def call(identity, tool, **values):
    with tempfile.NamedTemporaryFile("w", suffix=".json") as request:
        json.dump(values, request)
        request.flush()
        command = [root / "local" / "resortctl", root / "local" / f"{identity}.json", tool, request.name]
        result = subprocess.run(command, capture_output=True, text=True, timeout=20)
    if result.returncode:
        raise SystemExit(f"{identity} {tool}: {result.stdout}{result.stderr}")
    return json.loads(result.stdout)


def public(path):
    with urlopen(origin + path, timeout=5) as response:
        return json.load(response)


def cards(value):
    return set(card_name.findall(json.dumps(value)))


def audit(match):
    replay = public("/api/matches/" + match)
    played = {event["card"] for event in replay["events"] if "card" in event}
    lobby = next(item for item in public("/api/lobby")["matches"] if item["id"] == match)
    outside = call(spectator, "read_match", match=match)
    assert not {"you", "hand", "sent", "received", "legal_cards"} & outside.keys()
    for value in (replay, lobby, outside):
        assert cards(value) <= played, "an unplayed card is public"
    views = [call(player, "read_match", match=match) for player in players]
    hands = [set(view.get("hand", [])) for view in views]
    for seat, view in enumerate(views):
        own = hands[seat] | set(view.get("sent", [])) | set(view.get("received", []))
        assert view["you"] == seat + 1 and cards(view) <= played | own, "a player sees another hand"
        assert len(hands[seat]) == view["match"]["position"]["card_counts"][seat] - (
            3 if view["match"]["position"]["phase"] == "passing" and view.get("sent") else 0)
    assert sum(map(len, hands)) == len(set().union(*hands)), "two players hold the same card"
    return views


match = call(players[0], "open_match", game="hearts")["match"]["id"]
print("table", match, flush=True)
for player in players[1:]:
    call(player, "join_match", match=match)
audits = 1
for player, view in zip(players, audit(match)):
    call(player, "pass_cards", match=match, cards=random.sample(view["hand"], 3))
    views = audit(match)
    audits += 1
for _ in range(args.stop_after):
    position = views[0]["match"]["position"]
    seat = position["seat"] - 1
    card = random.choice(views[seat]["legal_cards"])
    call(players[seat], "play_card", match=match, turn=position["turn"], card=card)
    views = audit(match)
    audits += 1
    time.sleep(args.pause)
position = views[0]["match"]["position"]
print(f"{audits} visibility audits passed; phase {position['phase']}")
if position["phase"] == "complete":
    for player, taken, score in zip(players, position["points_taken"], position["scores"]):
        print(f"{player}: took {taken}, scores {score}")
    print("winner:", ", ".join(players[seat - 1] for seat in position["winners"]))
