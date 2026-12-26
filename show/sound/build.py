"""Makes every sound: python build.py [folder for the WAV files] [names ...]
The MP3 files go to web/sounds, their loudness to levels.json."""
import json
import subprocess
import sys
import wave
import zlib
from pathlib import Path

import numpy as np

import park  # Adds its sounds to SOUNDS.
from sounds import SOUNDS
from synth import SR, loudness, peak

HERE = Path(__file__).resolve().parent
OUT = HERE.parent.parent / "web" / "sounds"
# A loop is played as copies that overlap by this much, with the same sound in both,
# so the silence that MP3 adds at the start of a file is never heard.
OVERLAP = 1.0
# Loudness inside the file: of the loudest 0.4 s for short sounds, of all of it for loops.
# How loud a layer is on the page is decided in src/sound.ts.
TARGET = {"loop": -23.0, "effect": -23.0, "moment": -20.0}
CEILING = -3.0


def make(name):
    layer, draw = SOUNDS[name]
    x = draw(np.random.default_rng(zlib.crc32(name.encode())))
    x = x - x.mean(axis=1, keepdims=True)
    x *= 10 ** ((TARGET[layer] - loudness(x, None if layer == "loop" else 0.4)) / 20)
    # A click so short that it would clip is left a little softer instead.
    x *= 10 ** (min(0.0, CEILING - peak(x)) / 20)
    return layer, x


def write(path, x):
    with wave.open(str(path), "wb") as file:
        file.setparams((2, 2, SR, 0, "NONE", ""))
        file.writeframes((np.clip(x, -1, 1).T * 32767).round().astype("<i2").tobytes())


if __name__ == "__main__":
    wavs = Path(sys.argv[1]) if len(sys.argv) > 1 else HERE / "wav"
    wavs.mkdir(parents=True, exist_ok=True)
    OUT.mkdir(parents=True, exist_ok=True)
    levels = json.loads((HERE / "levels.json").read_text()) if len(sys.argv) > 2 else {}
    for name in sys.argv[2:] or SOUNDS:
        layer, x = make(name)
        write(wavs / f"{name}.wav", x)
        seconds = x.shape[1] / SR
        if layer == "loop":
            x = np.concatenate([x, x[:, :round(OVERLAP * SR)]], axis=1)
        write(wavs / f"{name}.tmp", x)
        rate = "64k" if layer == "loop" else "80k"
        subprocess.run(["ffmpeg", "-v", "error", "-y", "-f", "wav", "-i", wavs / f"{name}.tmp", "-map_metadata", "-1", "-fflags", "+bitexact", "-flags:a", "+bitexact", "-c:a", "libmp3lame", "-b:a", rate, OUT / f"{name}.mp3"], check=True)
        (wavs / f"{name}.tmp").unlink()
        levels[name] = {"layer": layer, "seconds": round(seconds, 4), "lufs": round(loudness(x, None if layer == "loop" else 0.4), 1), "peak": round(peak(x), 1), "bytes": (OUT / f"{name}.mp3").stat().st_size}
        print(name, levels[name])
    (HERE / "levels.json").write_text(json.dumps(levels, indent=1) + "\n")
