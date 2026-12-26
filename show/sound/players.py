"""The players of the tunes, on top of the tones in synth.py, and the way a melody is written down."""
import numpy as np

from synth import SR, band, ends, hz, noise, struck, times


def kalimba(note, seconds):
    f = hz(note)
    x = struck(f, seconds, [(1, 1, 1.5), (2, 0.16, 0.8), (5.42, 0.11, 0.22), (8.1, 0.04, 0.1)], 0.003)
    return x


def whistle(note, seconds, rng):
    """Someone who whistles while walking: slides into the note, and some air goes along."""
    t = times(seconds + 0.18)
    bend = -0.35 * np.exp(-t / 0.045) + 0.13 * np.sin(2 * np.pi * 5.1 * t) * np.clip((t - 0.25) / 0.4, 0, 1)
    phase = 2 * np.pi * np.cumsum(hz(note + bend)) / SR
    air = band(noise(len(t) / SR, rng), hz(note) * 0.8, hz(note) * 1.3)[:len(t)]
    return ends(np.sin(phase) + 0.05 * np.sin(2 * phase) + 0.05 * air, 0.07, 0.16)


def bass(note, seconds):
    """The upper waves are strong on purpose: a phone does not play the lowest one."""
    f = hz(note)
    x = struck(f, seconds, [(1, 1, 1.6), (2, 0.55, 1.1), (3, 0.3, 0.7), (4, 0.14, 0.4), (5, 0.06, 0.25)], 0.008)
    return ends(x, 0.004, 0.09)


def pad(notes, seconds):
    t = times(seconds)
    out = np.zeros((2, len(t)))
    for number, note in enumerate(notes):
        for side, off in ((0, -0.05), (1, 0.05)):
            f = hz(note + off)
            out[side] += np.sin(2 * np.pi * f * t + number) + 0.25 * np.sin(4 * np.pi * f * t + number) + 0.08 * np.sin(6 * np.pi * f * t)
    return np.stack([ends(side, 0.7, 0.7) for side in out])


def shaker(rng):
    return ends(band(noise(0.08, rng), 4500, 10000), 0.018, 0.05)


def hand_drum(freq, seconds=0.3):
    t = times(seconds)
    phase = 2 * np.pi * np.cumsum(freq * (1 + 0.35 * np.exp(-t / 0.018))) / SR
    return ends((np.sin(phase) + 0.3 * np.sin(1.59 * phase)) * np.exp(-t / 0.075), 0.002, 0.05)


def tune(text):
    """Bars of note:beats, one after the other; a dash is a rest. '66:1 69:2' starts on the first beat."""
    bars = []
    for bar in text.split("|"):
        beat, notes = 0, []
        for word in bar.split():
            note, long = word.split(":")
            if note != "-":
                notes.append((beat, int(note), float(long)))
            beat += float(long)
        bars.append(notes)
    return bars


def chime(note, seconds):
    """A small bell played with a soft hammer."""
    return struck(hz(note), seconds, [(1, 1, 1.3), (2, .12, .9), (2.76, .2, .45), (5.4, .07, .2)], 0.003)


def sleigh(rng, ring):
    """A strap of little bells: many high tones that do not fit together, and the rattle inside them."""
    t = times(0.22)
    x = sum(np.sin(2 * np.pi * f * t + p) for f, p in ring) / len(ring) ** 0.5
    return ends((x + 0.35 * band(noise(0.22, rng), 5500, 11000)) * np.exp(-t / 0.055), 0.004, 0.06)


def deep(note, seconds):
    return ends(struck(hz(note), seconds, [(1, 1, 1.4), (2, .6, 1), (3, .3, .6), (4, .14, .35)], 0.01), 0.004, 0.1)


def choir(notes, seconds, edge):
    """Soft voices without words; each side is tuned a little apart, which makes them wide."""
    t = times(seconds)
    out = np.zeros((2, len(t)))
    for number, note in enumerate(notes):
        for side, off in ((0, -0.06), (1, 0.06)):
            f = hz(note + off)
            out[side] += sum(size * np.sin(2 * np.pi * k * f * t + number * k) for k, size in ((1, 1), (2, .4), (3, .16), (4, .05)))
    return np.stack([ends(side, edge, edge) for side in out])


def vibes(note, seconds):
    t = times(seconds)
    x = struck(hz(note), seconds, [(1, 1, 2.6), (4, .13, .5), (10, .03, .08)], .004)
    return x * (1 - .22 * (1 + np.sin(2 * np.pi * 4.6 * t)) / 2)


def clarinet(note, seconds):
    """A tube closed at one end sounds the odd waves only."""
    t = times(seconds + .1)
    f = hz(note) * (1 + .003 * np.sin(2 * np.pi * 5 * t) * np.clip((t - .2) / .3, 0, 1))
    phase = 2 * np.pi * np.cumsum(f) / SR
    return ends(np.sin(phase) + .3 * np.sin(3 * phase) + .13 * np.sin(5 * phase) + .05 * np.sin(2 * phase) + .04 * np.sin(7 * phase), .03, .1)


def accordion(note, seconds, dark=1.25):
    """Two reeds a little apart beat against each other. The higher `dark`, the softer the overtones."""
    t = times(seconds)
    x = sum(np.sin(2 * np.pi * k * hz(note + off) * t) / k ** dark for off in (-.07, .07) for k in range(1, 9) if k * hz(note) < 9000)
    return ends(x * .5, .025, .06)


def block(freq):
    return struck(freq, .14, [(1, 1, .09), (2.7, .35, .04)], .001)


def brush(rng):
    return ends(band(noise(.14, rng), 2500, 8000), .03, .09)
