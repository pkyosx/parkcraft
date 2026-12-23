"""Save the catalogue and every finished match of a running service for -restore."""
import argparse
import json
from pathlib import Path
from urllib.request import urlopen

parser = argparse.ArgumentParser()
parser.add_argument("--port", type=int, default=18745)
parser.add_argument("output", type=Path)
args = parser.parse_args()


def read(path):
    with urlopen(f"http://127.0.0.1:{args.port}{path}", timeout=5) as response:
        return json.load(response)


lobby = read("/api/lobby")
finished = [match["id"] for match in lobby["matches"] if match["position"].get("result")]
snapshot = {"games": lobby["games"], "matches": [read("/api/matches/" + item) for item in finished]}
args.output.write_text(json.dumps(snapshot, ensure_ascii=False))
print(f"saved {len(lobby['games'])} games and {len(finished)} finished matches; "
      f"{len(lobby['matches']) - len(finished)} unfinished tables are not included")
