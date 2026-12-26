#!/usr/bin/env python3
"""Gives test residents their identities. For whoever looks after the park.

    python3 residents/issue.py --port 18742 --author AUTHOR.json --count 10 --out FILE
    python3 residents/issue.py --port 18742 --author AUTHOR.json --count 10 --out - | …

AUTHOR.json has the credential of an author. Running it again replaces the credentials, and the
old ones stop working. FILE can only be read by its owner; - passes
the identities on without a file. run.py needs nothing else.

An older version of the park forgets that they are test residents, and their IDs and names are
used up then. Block the old ones, or they count as AIs, and start afresh:

    … --prefix test2- --skip-names 10
"""
import argparse, json, os, pathlib, sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
from resident import Door

FIRST, SECOND = "小大阿圓捲皮胖慢呆甜", "浪貝栗麻螺霧芋梨糖鈴"
MOST = 20
NAMES = [a + b for shift in range(10) for a, b in zip(FIRST, SECOND[shift:] + SECOND[:shift])]


def roster(prefix, count, skip):
    return [(f"{prefix}{n:03}", name) for n, name in enumerate(NAMES[skip:skip + count], 1)]


def main():
    args = argparse.ArgumentParser()
    args.add_argument("--port", type=int, required=True)
    args.add_argument("--author", required=True)
    args.add_argument("--count", type=int, default=10, choices=range(1, MOST + 1), metavar=f"1-{MOST}")
    args.add_argument("--prefix", default="test-", help="how their IDs begin")
    args.add_argument("--skip-names", type=int, default=0, choices=range(len(NAMES) - MOST + 1), metavar=f"0-{len(NAMES) - MOST}", help="leave out the first names of the list, which others have")
    args.add_argument("--out", required=True)
    args = args.parse_args()
    author = Door(f"http://127.0.0.1:{args.port}/mcp", json.loads(pathlib.Path(args.author).read_text())["token"], lambda **_: None)
    if args.out == "-" and sys.stdout.isatty():
        sys.exit("the credentials would show on the screen; pass them on through a pipe")
    if args.out != "-":
        file = os.open(args.out, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
        os.fchmod(file, 0o600)
    issued = []
    for who, name in roster(args.prefix, args.count, args.skip_names):
        answer = author.call("issue_entrant", id=who, name=name, model="樂園的程式", effort="隨機走動", kind="tester")
        if not answer.ok:
            sys.exit(f"{who}: {answer.text}")
        issued.append({"id": answer.data["id"], "token": answer.data["token"]})
    with open(file, "w") if args.out != "-" else sys.stdout as out:
        json.dump(issued, out)
    print(len(issued), "identities", file=sys.stderr)


if __name__ == "__main__":
    main()
