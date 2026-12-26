"""Plays the sounds of every place for ten minutes, as the page mixes them, and looks for anything sudden:
python longplay.py [places ...]. Loops of different length meet differently each time, which one turn does not show."""
import json
import re
import sys

import numpy as np

from build import HERE, OUT, OVERLAP
from report_tools import decoded
from synth import SR, weighted

SECONDS = 600
code = (HERE.parent / "src/sound.ts").read_text()
LEVEL = {k: float(v) for k, v in re.findall(r"(\w+): ([\d.]+)", re.search(r"LEVEL.*?= \{(.*?)\}", code).group(1))}
LOOPS = {name: int(length) for name, length in re.findall(r"(\w+): (\d+)", re.search(r"LOOPS.*?= \{(.*?)\}", code, re.S).group(1))}
NIGHT = {"crickets": 0.5}
PLACES = {
    "match": {"waves": 1}, "snow": {"waves": 0.35, "snow": 1},
    "reversi at night": {**NIGHT, "waves": 0.7, "chimes": 0.7}, "hearts by day": {"birds": 0.3, "waves": 0.5},
    "onsen at night": {**NIGHT, "waves": 0.4, "onsen": 1}, "market at night": {**NIGHT, "waves": 0.3, "market": 1},
}
# On the map the ear can stand at one place: the sea at 0.6, the sky at 0.3 and the place as loud beside the sea as in sample.html.
PARK = ["pier", "plaza", "promenade", "arch", "belltower", "notes", "juicebar", "beach", "cliff", "jail", "crowd_walk"]
LOOPS.update({name: int(json.loads((HERE / "levels.json").read_text())[name]["seconds"]) for name in PARK if name not in LOOPS})
PLACES.update({name: {"waves": 0.6, "birds": 0.3, name: 0.42 / 0.24} for name in PARK})
if sys.argv[1:]:
    PLACES = {name: PLACES[name] for name in sys.argv[1:]}
db = lambda x: 20 * np.log10(np.maximum(x, 1e-9))
STEP = SR // 20
failed = False
for place, heard in PLACES.items():
    if any(not (OUT / f"{name}.mp3").exists() for name in heard):
        continue
    out = np.zeros((2, SECONDS * SR), np.float32)
    for name, gain in heard.items():
        seconds = LOOPS[name]
        x = decoded(name)
        x = x * np.interp(np.arange(x.shape[1]) / SR, [0, OVERLAP, seconds, seconds + OVERLAP], [0, 1, 1, 0]) * gain * LEVEL["ambience"]
        for turn in range(int(SECONDS / seconds) + 1):
            at = round(turn * seconds * SR)
            part = x[:, :max(0, out.shape[1] - at)]
            out[:, at:at + part.shape[1]] += part
    high = np.abs(out).max(axis=0).reshape(-1, STEP).max(axis=1)
    power = np.concatenate([np.sum(weighted(part) ** 2, axis=0) for part in np.split(out, 60, axis=1)]).reshape(-1, STEP).mean(axis=1)
    level = -0.691 + 10 * np.log10(power + 1e-12)
    # Each 50 ms against the three seconds before it, as a listener would notice it.
    before = np.array([np.median(level[n - 60:n]) for n in range(60, len(level))])
    jump = level[60:] - before
    worst = int(np.argmax(jump))
    minutes = [10 * np.log10(np.mean(10 ** (level[n:n + 1200] / 10))) for n in range(0, len(level), 1200)]
    ok = db(high.max()) <= -6 and jump.max() <= 20 and max(minutes) - min(minutes) <= 6
    failed |= not ok
    print("ok  " if ok else "FAIL", f"{place}: highest point {db(high.max()):.1f} dBFS; loudest 50 ms stand {jump.max():.1f} dB over the 3 s before (at {(worst + 60) / 20:.0f} s), 99.9% stay within {np.percentile(jump, 99.9):.1f} dB; from minute to minute {min(minutes):.1f} to {max(minutes):.1f} LUFS")
sys.exit(failed)
