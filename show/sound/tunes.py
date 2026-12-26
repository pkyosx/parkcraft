"""The tunes of the islands: python tunes.py [folder for the WAV files] [names ...]
Written for this park, note by note, and played by the instruments in synth.py; no recording
and no existing song is used. The same numbers give the same file every time.

Every tune has 32 bars of four at 96 beats a minute, 80 seconds, and holds the call of the
park, F# A B E' | D' C#' A. So one island can take over from another on the same beat."""
import json
import subprocess
import sys
from pathlib import Path

import numpy as np

import christmas  # noqa: F401, adds its tunes to SOUNDS
import evenings
import harbour  # noqa: F401
import islands  # noqa: F401
import new_islands  # noqa: F401
from build import HERE, OUT, OVERLAP, make, write
from synth import SR, loudness, peak

# The file of a tune: the island as the server calls it, and the sky.
TUNES = {"christmas_day": "christmas-day", "christmas_night": "christmas-night",
         "harbour": "gate-day", "harbour_dusk": "gate-dusk", "harbour_night": "gate-night", "castle": "reversi-day", "tent": "hearts-day", "beacon": "lighthouse-day",
         "snowman": "snow-day", "ninety_nine": "ninetynine-day", "boaster": "bluff-day", "hot_spring": "onsen-day", "night_market": "market-day"}
TUNES |= {f"{name}_{sky}": TUNES[name].replace("day", sky) for name in evenings.ISLANDS for sky in ("dusk", "night")}
FOLDER = OUT.parent / "tunes"

if __name__ == "__main__":
    wavs = Path(sys.argv[1])
    wavs.mkdir(parents=True, exist_ok=True)
    FOLDER.mkdir(parents=True, exist_ok=True)
    listed = HERE / "tunes.json"
    levels = json.loads(listed.read_text()) if listed.exists() else {}
    for name in sys.argv[2:] or TUNES:
        _, x = make(name)
        file = FOLDER / f"{TUNES[name]}.mp3"
        write(wavs / f"{name}.wav", x)
        whole = wavs / f"{name}.tmp"
        write(whole, np.concatenate([x, x[:, :round(OVERLAP * SR)]], axis=1))
        subprocess.run(["ffmpeg", "-v", "error", "-y", "-f", "wav", "-i", whole, "-map_metadata", "-1", "-fflags", "+bitexact", "-flags:a", "+bitexact", "-c:a", "libmp3lame", "-b:a", "64k", file], check=True)
        whole.unlink()
        levels[name] = {"seconds": x.shape[1] / SR, "lufs": round(loudness(x, None), 1), "peak": round(peak(x), 1), "bytes": file.stat().st_size}
        print(name, levels[name])
    listed.write_text(json.dumps(levels, indent=1) + "\n")
