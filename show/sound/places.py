"""Looks inside the loops of the places in the park, because whoever builds them may not hear them:
python places.py FOLDER_FOR_THE_PICTURES [names ...] [--numbers, without pictures]. Exits with 1 when a limit is broken."""
import sys
import zlib
from pathlib import Path

import numpy as np

import park
from report_tools import decoded
from sounds import SOUNDS
from synth import SR, weighted

folder = Path(sys.argv[1])
folder.mkdir(parents=True, exist_ok=True)
names = [word for word in sys.argv[2:] if not word.startswith("--")] or [name for name, (layer, make) in SOUNDS.items() if layer == "loop" and make.__module__ == "park"]
STEP = SR // 50
failed = False


def planned(name):
    """The moments that the program chose for its events, one list for each kind of event."""
    lists, real = [], park.irregular

    def listen(rng, length, count, tail):
        at = real(rng, length, count, tail)
        lists.append((at, length, tail))
        return at

    park.irregular = listen
    try:
        SOUNDS[name][1](np.random.default_rng(zlib.crc32(name.encode())))
    finally:
        park.irregular = real
    return lists


def rhythm(level, longest):
    """How much the loudness resembles itself some time later, at worst: 1 is a clock, 0 is chance."""
    x = np.maximum(0, np.diff(level))
    x = np.convolve(x, np.hanning(7), "same")
    x -= x.mean()
    power = np.abs(np.fft.rfft(x)) ** 2
    same = np.fft.irfft(power, len(x))
    same /= same[0]
    lags = slice(round(0.4 * 50), round(longest * 50))
    worst = int(np.argmax(same[lags])) + lags.start
    return same[worst], worst / 50


for name in names:
    x = decoded(name)
    x = x[:, SR // 2:x.shape[1] // SR * SR - SR // 2]
    power = np.sum(np.abs(np.fft.rfft(x)) ** 2, axis=0)
    f = np.fft.rfftfreq(x.shape[1], 1 / SR)
    share = lambda low, high=SR: power[(f >= low) & (f < high)].sum() / power.sum()
    # One narrow tone that stands far above its neighbours would whistle.
    fine = np.sqrt(np.mean(np.abs(np.fft.rfft(x.mean(axis=0)[:x.shape[1] // SR * SR].reshape(-1, SR) * np.hanning(SR))) ** 2, axis=0))[300:8000]
    around = np.array([np.median(fine[max(0, n - 60):n + 60]) for n in range(len(fine))])
    tone = 20 * np.log10(fine / around)
    heard = np.sum(weighted(x) ** 2, axis=0)
    heard = heard[:len(heard) // STEP * STEP].reshape(-1, STEP).mean(axis=1)
    level = 10 * np.log10(heard + 1e-12)
    long = 10 * np.log10(np.convolve(heard, [0.4, 0.4, 0.2], "same") + 1e-12)
    jump = max(long[n] - np.median(level[n - 150:n]) for n in range(150, len(level)))
    same, lag = rhythm(level, x.shape[1] / SR / 2)
    ok = share(500) >= 0.25 and share(8000) <= 0.08 and same < 0.35
    said = []
    for at, length, tail in planned(name):
        gaps = np.sort(np.append(np.diff(at), length - at[-1] + at[0]))
        apart = np.diff(gaps).min()
        ok &= at[0] >= 0 and at[-1] + tail <= length + 1e-6 and apart > 0.03
        said.append(f"{len(at)} events, gaps {gaps[0]:.1f} to {gaps[-1]:.1f} s, two most alike {apart * 1000:.0f} ms apart")
    failed |= not ok
    print("ok  " if ok else "FAIL", f"{name}: above 500 Hz {share(500):.0%}, above 2 kHz {share(2000):.0%}, above 8 kHz {share(8000):.1%}; narrowest tone {tone.max():.0f} dB over its neighbours at {300 + int(tone.argmax())} Hz; loudest 50 ms {jump:.1f} dB over the 3 s before; repeats itself at most {same:.2f} (after {lag:.1f} s); " + "; ".join(said))

if "--numbers" not in sys.argv:
    import matplotlib
    matplotlib.use("Agg")
    import matplotlib.pyplot as plt
    for name in names:
        x = decoded(name).mean(axis=0)
        fig, (top, low) = plt.subplots(2, 1, figsize=(15, 6.5), height_ratios=[1, 3], constrained_layout=True, sharex=True)
        t = np.arange(len(x)) / SR
        top.plot(t[::20], x[::20], lw=0.4, color="#4b2f6e")
        top.set_title(name)
        low.specgram(x + 1e-9, NFFT=2048, Fs=SR, noverlap=1024, vmin=-130, vmax=-45, cmap="magma")
        low.set_yscale("symlog", linthresh=1000)
        low.set_ylim(80, 14000)
        low.set_yticks([125, 250, 500, 1000, 2000, 4000, 8000], ["125", "250", "500", "1k", "2k", "4k", "8k"])
        low.set_xlim(0, len(x) / SR)
        fig.savefig(folder / f"{name}.png", dpi=70)
        plt.close(fig)
sys.exit(failed)
