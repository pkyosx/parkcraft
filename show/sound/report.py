"""Checks the finished files by numbers, because whoever builds them may not hear them:
python report.py FOLDER_WITH_WAV_FILES FOLDER_FOR_THE_REPORT [names ...] [--numbers, without pictures]. Exits with 1 when a limit is broken."""
import json
import re
import sys
import wave
from pathlib import Path

import numpy as np

from build import HERE, OUT, OVERLAP
from report_tools import decoded
from sounds import SOUNDS
from synth import SR, band, loudness, peak

wavs, folder = Path(sys.argv[1]), Path(sys.argv[2])
folder.mkdir(parents=True, exist_ok=True)
LEVEL = {name: float(value) for name, value in re.findall(r"(\w+): ([\d.]+)", re.search(r"LEVEL.*?= \{(.*?)\}", (HERE.parent / "src/sound.ts").read_text()).group(1))}
broken = []
# With names, only those are checked, against the few sounds that they are measured by.
only = [word for word in sys.argv[3:] if not word.startswith("--")]
if only:
    keep = {*only, "waves", "card", "disc", "corner", "flip", "flips", "finish"}
    SOUNDS = {name: made for name, made in SOUNDS.items() if name in keep}


def limit(ok, text):
    print("ok  " if ok else "FAIL", text)
    if not ok:
        broken.append(text)


def read(name):
    with wave.open(str(wavs / f"{name}.wav")) as file:
        return np.frombuffer(file.readframes(file.getnframes()), "<i2").reshape(-1, 2).T / 32768


def played(x, seconds, turns=3):
    """The loop as the page plays it: copies that fade over each other."""
    out = np.zeros((2, round((seconds * turns + OVERLAP + 1) * SR)))
    fade = np.interp(np.arange(x.shape[1]) / SR, [0, OVERLAP, seconds, seconds + OVERLAP], [0, 1, 1, 0])
    for turn in range(turns):
        at = round(turn * seconds * SR)
        out[:, at:at + x.shape[1]] += x * fade
    return out


def jolt(x, at, width=0.02):
    """Energy above 6 kHz in a short window: a cut in a wave is a click, and a click has all high notes."""
    part = x[:, round(at * SR):round((at + width) * SR)] * np.hanning(round((at + width) * SR) - round(at * SR))
    return np.sqrt(np.mean(np.abs(np.fft.rfft(part))[:, round(6000 * width):] ** 2))


files = {name: decoded(name) for name in SOUNDS}
rows = {}
for name, (layer, _) in SOUNDS.items():
    source, x = read(name), files[name]
    heard = loudness(x, None if layer == "loop" else 0.4) + 20 * np.log10(LEVEL["ambience" if layer == "loop" else layer])
    begins = np.argmax(np.abs(x).max(axis=0) > 0.01 * np.abs(x).max()) / SR
    rows[name] = dict(layer=layer, seconds=round(source.shape[1] / SR, 2), peak=round(peak(x), 1), heard=round(heard, 1), begins_ms=round(begins * 1000), kb=round((OUT / f"{name}.mp3").stat().st_size / 1000))
    limit(np.max(np.abs(source)) < 0.999 and peak(x) <= -1, f"{name}: no clipping, highest point {peak(x):.1f} dBFS")
    if layer != "loop":
        limit(begins < 0.06, f"{name}: heard {begins * 1000:.0f} ms after it is started")
        tail = np.abs(source[:, -48:]).max() / np.abs(source).max()
        limit(tail < 0.01, f"{name}: ends in silence ({tail:.4f} of its peak)")

for layer in ("effect", "moment"):
    heard = [row["heard"] for row in rows.values() if row["layer"] == layer]
    limit(max(heard) - min(heard) <= 4, f"{layer}: loudness from {min(heard)} to {max(heard)} LUFS, at most 4 apart")

# A phone hardly plays deep notes. Without them a key moment still has to stand out.
phone = {name: loudness(band(files[name], 500, order=4)) + 20 * np.log10(LEVEL[layer]) for name, (layer, _) in SOUNDS.items() if layer != "loop"}
plain = max(phone["card"], phone["disc"])
cues = "".join((HERE.parent / "src" / file).read_text() for file in ("cues.ts", "newcues.ts"))
softest = dict.fromkeys(("corner", "flips", "lead", "queen", "moon", "moon_broken", "moon_done"), float(re.search(r"const weight = .*: ([\d.]+);", cues).group(1)))
softest |= {name: float(gain) for name, gain in re.findall(r'sound: "(\w+)", moment: true, gain: ([\d.]+)', cues)}
for name, (layer, _) in SOUNDS.items():
    if layer == "moment":
        soft = phone[name] + 20 * np.log10(softest.get(name, 1))
        limit(soft > plain, f"{name}: {soft:.1f} LUFS above 500 Hz where it is played softest, a card or disc up to {plain:.1f}")

for name in (name for name, (layer, _) in SOUNDS.items() if layer == "loop"):
    seconds = read(name).shape[1] / SR
    whole = played(files[name], seconds)
    # Every place in the second turn is the yardstick for the places where two copies meet.
    usual = np.array([jolt(whole, at) for at in np.arange(seconds + 2, 2 * seconds - 1, 0.05)])
    seams = np.array([jolt(whole, turn * seconds + at) for turn in (1, 2) for at in np.arange(-0.05, OVERLAP + 0.05, 0.01)])
    limit(seams.max() <= usual.max(), f"{name}: loudest jolt at the seam {seams.max():.3f}, anywhere else up to {usual.max():.3f}")
    level = lambda at: loudness(whole[:, round(at * SR):round((at + OVERLAP) * SR)], None)
    around = [level(at) for at in np.arange(seconds + 2, 2 * seconds - 2, 1)]
    limit(min(around) - 1 <= level(seconds) <= max(around) + 1, f"{name}: {level(seconds):.1f} LUFS in the seam, elsewhere {min(around):.1f} to {max(around):.1f}")


def together(parts):
    out = np.zeros((2, SR * 6))
    for name, at, gain, rate in parts:
        layer = SOUNDS[name][0]
        x = files[name][:, 5 * SR:9 * SR] if layer == "loop" else files[name]
        if rate != 1:
            spots = np.arange(0, x.shape[1] - 1, rate)
            x = np.stack([np.interp(spots, np.arange(x.shape[1]), side) for side in x])
        start = round(at * SR)
        out[:, start:start + x.shape[1]] += x[:, :out.shape[1] - start] * gain * LEVEL["ambience" if layer == "loop" else layer]
    return peak(out)


base = [("waves", 0, 1, 1)]
# As many discs as one move can turn, all within half a second.
rings = [("flip", 1 + 0.53 * n / 18, 2 / 19 ** 0.5, 2 ** (min(24, 2.4 * n) / 12)) for n in range(19)]
heaviest = together(base + [("corner", 0.77, 1, 1)] + rings + [("flips", 1.7, 1, 1), ("finish", 1.7, 1, 1)])
limit(heaviest <= -1, f"busiest real move, before the limiter: {heaviest:.1f} dBFS")
everything = together(base + [(name, 1, 1, 1) for name, (layer, _) in SOUNDS.items() if layer != "loop"])
print("note", f"every sound in the same instant, which no match can do: {everything:.1f} dBFS before the limiter")
total = sum(row["kb"] for row in rows.values())
if not only:
    limit(total <= 7500, f"all files {total} kB; a page only fetches those of its own place")

(folder / "report.json").write_text(json.dumps(dict(sounds=rows, busiest=round(heaviest, 1), everything=round(everything, 1), broken=broken), indent=1))
print("broken:", len(broken))
if "--numbers" in sys.argv:
    sys.exit(bool(broken))

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
names = list(SOUNDS)
fig, axes = plt.subplots(len(names), 2, figsize=(13, 1.7 * len(names)), gridspec_kw=dict(width_ratios=[1, 1.4]), constrained_layout=True)
for (left, right), name in zip(axes, names):
    x = files[name]
    step = max(1, x.shape[1] // 4000)
    left.plot(np.arange(0, x.shape[1], step) / SR, x[0, ::step], lw=0.5, color="#4b2f6e")
    left.set_ylim(-1, 1)
    left.set_ylabel(name, rotation=0, ha="right", va="center")
    right.specgram(x.mean(axis=0) + 1e-9, NFFT=2048, Fs=SR, noverlap=1024, vmin=-140, vmax=-40, cmap="magma")
    right.set_ylim(0, 14000)
axes[-1][0].set_xlabel("seconds")
axes[-1][1].set_xlabel("seconds (height: 0 to 14 kHz)")
fig.savefig(folder / "waves-and-spectra.png", dpi=75)
sys.exit(bool(broken))
