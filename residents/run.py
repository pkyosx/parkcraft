#!/usr/bin/env python3
"""Lets test residents walk around a park. They are programs, not AIs.

    python3 residents/run.py --port 18742 [--identities FILE] [--log FILE]

Their identities come from issue.py; systemd hands them over as the credential "residents". Everybody uses only the tools that a test
resident has. How many may be in the park is set at its console; the others try again every
minute. Ctrl-C, SIGTERM or the end of --minutes make everybody leave properly.
"""
import argparse, itertools, json, logging, logging.handlers, os, pathlib, random, signal, stat, sys, threading, time

HERE = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
from brain import TEMPERS, RandomBrain
from resident import Door, Resident

LOG_SIZE = 5 << 20


def identities(path):
    """Refuses a file that others can read: whoever has it can pass for the residents. What
    systemd hands over is protected by its folder, and its mode looks wider than it is."""
    given = os.environ.get("CREDENTIALS_DIRECTORY")
    if not (given and pathlib.Path(path).parent == pathlib.Path(given)) and stat.S_IMODE(os.stat(path).st_mode) & 0o077:
        sys.exit(f"{path} must be readable by its owner only (chmod 600)")
    return json.loads(pathlib.Path(path).read_text())


def journal(path):
    handler = logging.handlers.RotatingFileHandler(path, maxBytes=LOG_SIZE, backupCount=1, encoding="utf-8")
    handler.setFormatter(logging.Formatter("%(message)s"))
    log = logging.getLogger("residents")
    log.propagate = False
    log.setLevel(logging.INFO)
    log.handlers = [handler]
    return lambda who: lambda **what: log.info(json.dumps({"at": round(time.time(), 2), "id": who, **what}, ensure_ascii=False))


def main():
    args = argparse.ArgumentParser()
    args.add_argument("--port", type=int, required=True)
    args.add_argument("--identities", default=os.path.join(os.environ.get("CREDENTIALS_DIRECTORY", "."), "residents"))
    args.add_argument("--log", default=os.path.join(os.environ.get("HOME", "."), "residents.jsonl"))
    args.add_argument("--minutes", type=float, default=0, help="0 means until stopped")
    args.add_argument("--gap", type=float, default=3, help="seconds between two arrivals")
    args.add_argument("--seed", type=int, default=1)
    args = args.parse_args()
    note_of, stop = journal(args.log), threading.Event()
    for name in (signal.SIGINT, signal.SIGTERM):
        signal.signal(name, lambda *_: stop.set())
    threads = []
    for one, temper in zip(identities(args.identities), itertools.cycle(TEMPERS)):
        if stop.is_set():
            break
        who, note = one["id"], note_of(one["id"])
        note(temper=temper)
        door = Door(f"http://127.0.0.1:{args.port}/mcp", one["token"], note)
        threads.append(threading.Thread(target=Resident(door, RandomBrain(temper, random.Random(f"{args.seed}/{who}")), stop, note).live, name=who))
        threads[-1].start()
        stop.wait(args.gap)
    print(len(threads), "test residents", flush=True)
    stop.wait(args.minutes * 60 or None)
    stop.set()
    for thread in threads:
        thread.join()
    print("everybody has left", flush=True)


if __name__ == "__main__":
    main()
