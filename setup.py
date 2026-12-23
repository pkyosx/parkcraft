import argparse
from pathlib import Path
import json
import os
import secrets

parser = argparse.ArgumentParser()
parser.add_argument("--port", type=int, default=18745)
port = parser.parse_args().port
root = Path(__file__).resolve().parent
local = root / "local"
local.mkdir(mode=0o700, exist_ok=True)
identity_path = root / "identities.json"
seats = ["one", "two", "three", "four"]
roles = [("author", "author"), ("check-author", "author")]
roles.extend((f"{group}-{seat}", "player") for group in ("player", "check") for seat in seats)


def write_private(path, payload):
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    with os.fdopen(fd, "w") as output:
        json.dump(payload, output)


identities = json.loads(identity_path.read_text()) if identity_path.exists() else []
known = {identity["name"] for identity in identities}
missing = [
    {"name": name, "role": role, "token": secrets.token_urlsafe(32)}
    for name, role in roles if name not in known
]
if missing:
    identities.extend(missing)
    draft = root / "local" / "identities.new"
    draft.unlink(missing_ok=True)
    write_private(draft, identities)
    draft.replace(identity_path)

for identity in identities:
    path = local / (identity["name"] + ".json")
    if not path.exists():
        write_private(
            path,
            {"url": f"http://127.0.0.1:{port}/mcp", "token": identity["token"]},
        )
