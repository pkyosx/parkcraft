"""Checks the tunes by numbers: python check_tunes.py [names ...]. Exits with 1 when a limit is broken.
The page repeats a file from START to START + its length, so those two places have to hold the same sound."""
import json
import sys

import numpy as np

from build import HERE
from report_tools import decoded
from synth import SR, band, loudness, peak
from tunes import TUNES

START = 0.5
AMBIENCE, MUSIC = 0.22, 0.35  # LEVEL in src/sound.ts
listed = json.loads((HERE / "tunes.json").read_text())
waves = decoded("waves")
broken = 0


def limit(ok, text):
    global broken
    broken += not ok
    print("ok  " if ok else "FAIL", text)


def jolt(x, middle, width=0.02):
    part = x[:, middle - round(width * SR / 2):middle + round(width * SR / 2)]
    return np.sqrt(np.mean(np.abs(np.fft.rfft(part * np.hanning(part.shape[1])))[:, round(6000 * width):] ** 2))


for name in sys.argv[1:] or listed:
    x = decoded(f"../tunes/{TUNES[name]}")
    n, a = round(listed[name]["seconds"] * SR), round(START * SR)
    turn = x[:, a:a + n]
    twice = np.concatenate([turn, turn], axis=1)
    limit(peak(x) <= -1, f"{name}: highest point {peak(x):.1f} dBFS")
    step = np.abs(twice[:, n] - twice[:, n - 1]).max()
    usual = np.quantile(np.abs(np.diff(turn)).max(axis=0), 0.99)
    limit(step <= usual, f"{name}: step at the seam {step:.4f}, 99 of 100 other steps are below {usual:.4f}")
    others = [jolt(twice, at) for at in range(SR, n - SR, SR // 20)]
    limit(jolt(twice, n) <= np.quantile(others, 0.95), f"{name}: high notes at the seam {jolt(twice, n):.3f}, elsewhere up to {max(others):.3f}, middle {np.median(others):.3f}")
    bars = [loudness(turn[:, at:at + 5 * SR], None) for at in range(0, n - 5 * SR + 1, 5 * SR)]
    limit(max(bars) - min(bars) <= 5, f"{name}: every 5 seconds between {min(bars):.1f} and {max(bars):.1f} LUFS")
    whole, phone = loudness(turn, None), loudness(band(turn, 500, order=4), None)
    limit(whole - phone <= 6, f"{name}: {whole:.1f} LUFS, {phone:.1f} above 500 Hz as on a phone")
    sea = np.concatenate([waves[:, :52 * SR]] * 2, axis=1)[:, :n]
    both = MUSIC * turn + AMBIENCE * sea
    limit(peak(both) <= -6, f"{name}: with the sea, as loud as on the page, highest point {peak(both):.1f} dBFS; tune {loudness(MUSIC * turn, None):.1f}, sea {loudness(AMBIENCE * sea, None):.1f} LUFS")
sys.exit(bool(broken))
