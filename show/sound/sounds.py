"""Every sound of the park and how it is made. Each function answers a stereo track.
SOUNDS lists the layer a sound belongs to, which decides how loud it is."""
import numpy as np

from synth import (SR, band, bell, ends, hz, marimba, noise, pan, pluck, put, reed, ring_noise, room, struck, times)

SOUNDS = {}


def sound(layer):
    def add(make):
        SOUNDS[make.__name__] = (layer, make)
        return make
    return add


def empty(seconds):
    return np.zeros((2, round(seconds * SR)))


# --- Around the park -------------------------------------------------------------------

@sound("loop")
def waves(rng):
    """Sea and breeze: seamless noise. Nine waves of different size and length swell and
    draw back; the water hisses more the higher the wave stands."""
    length = 52.0
    n = round(length * SR)
    t = np.arange(n) / SR
    out = np.zeros((2, n))
    starts = np.cumsum([0, 6.3, 5.1, 7.2, 4.8, 6.6, 5.6, 6.9, 4.4])
    sizes = [0.75, 0.5, 1.0, 0.45, 0.7, 0.9, 0.5, 0.8, 0.6]
    rises = [2.6, 2.1, 3.1, 1.9, 2.5, 2.9, 2.0, 2.7, 2.2]
    swell, hiss = np.zeros(n), np.zeros(n)
    for start, size, rise in zip(starts, sizes, rises):
        since = (t - start) % length
        shape = np.where(since < rise, np.sin(np.pi / 2 * np.minimum(1, since / rise)) ** 2, np.exp(-(since - rise) / 1.9))
        # A wave lasts longer than the gap to the next one; its end is long gone after a whole turn.
        swell += size * shape
        after = (t - start - rise * 0.8) % length
        hiss += size * np.minimum(1, after / 0.7) * np.exp(-after / 2.6)
    for side in range(2):
        deep = ring_noise(length, rng, 1.6, 60, 500)
        mid = ring_noise(length, rng, 1.0, 250, 1800)
        foam = ring_noise(length, rng, 0.4, 1500, 6500)
        # A phone plays little below 300 Hz; there the splash has to say that this is water.
        splash = ring_noise(length, rng, 0.8, 900, 3000)
        air = ring_noise(length, rng, 1.2, 180, 900)
        gust = 0.6 + 0.4 * np.sin(2 * np.pi * (t / length * 3 + side * 0.13)) * np.sin(2 * np.pi * t / length * 2)
        out[side] = deep * (0.2 + 0.35 * swell) + mid * 0.6 * swell + splash * 0.4 * hiss + foam * 0.22 * hiss + air * 0.22 * gust
    return out


CHORDS = {
    "F": [53, 57, 60, 65], "Dm": [50, 57, 60, 65], "Bb": [46, 58, 62, 65], "C": [48, 55, 60, 64], "Am": [45, 57, 60, 64],
    "Gm": [43, 58, 62, 67], "C7": [48, 58, 60, 64], "F7": [53, 57, 63, 65], "Bbm": [46, 58, 61, 65],
}


def flute(note, seconds):
    t = times(seconds + 0.25)
    f = hz(note) * (1 + 0.004 * np.sin(2 * np.pi * 4.8 * t) * np.minimum(1, t / 0.4))
    phase = 2 * np.pi * np.cumsum(f) / SR
    return ends(np.sin(phase) + 0.12 * np.sin(2 * phase) + 0.05 * np.sin(3 * phase), 0.06, 0.22)


# --- Reversi ---------------------------------------------------------------------------

def knock(rng, deep=1.0, seconds=0.35):
    x = struck(392 * deep, seconds, [(1, 1, 0.16), (2.63, 0.6, 0.09), (4.9, 0.3, 0.05), (0.52, 0.7, 0.14)], 0.0008)
    x[:round(0.012 * SR)] += 0.5 * ends(band(noise(0.012, rng), 1500, 7000), 0.0005, 0.009)
    return x


@sound("effect")
def disc(rng):
    """A wooden disc set on a wooden board: four short tones and a click."""
    out = empty(0.5)
    put(out, knock(rng), 0)
    return room(out, rng, 0.3, 0.12)


@sound("effect")
def flip(rng):
    """One marimba note. The page plays it higher for every ring of discs that turns."""
    out = empty(0.9)
    put(out, marimba(72, 0.8, 0.4), 0)
    put(out, band(noise(0.05, rng), 1200, 5000) * np.linspace(1, 0, round(0.05 * SR)) ** 2, 0, 0.05)
    return room(out, rng, 0.4, 0.12)


@sound("moment")
def corner(rng):
    """A heavier disc and two bright bells, a fifth apart."""
    out = empty(2.0)
    put(out, knock(rng, 0.6, 0.5), 0, 1.1)
    put(out, pan(bell(84), -0.25), 0.10, 0.5)
    put(out, pan(bell(91), 0.25), 0.26, 0.55)
    return room(out, rng, 1.0, 0.2)


@sound("moment")
def flips(rng):
    """Nine marimba notes running up, then a chord that opens to both sides."""
    out = empty(2.2)
    for k, note in enumerate((65, 67, 69, 72, 74, 77, 79, 81, 84)):
        put(out, pan(marimba(note, 0.6, 0.3), -0.6 + k * 0.15), k * 0.055, 0.35 + 0.03 * k)
    for note, where in ((77, -0.4), (81, 0.0), (84, 0.3), (89, 0.5)):
        put(out, pan(marimba(note, 1.4, 0.4) + 0.35 * bell(note, 1.4), where), 0.56, 0.4)
    return room(out, rng, 1.0, 0.2)


@sound("moment")
def lead(rng):
    """Two notes that jump up, played twice as if to say: look!"""
    out = empty(1.6)
    for at, size in ((0, 0.7), (0.24, 1.0)):
        put(out, pan(marimba(72, 0.5, 0.2), -0.3), at, 0.6 * size)
        put(out, pan(marimba(79, 0.9, 0.2) + 0.2 * bell(79, 0.9), 0.3), at + 0.09, 0.6 * size)
    return room(out, rng, 0.8, 0.18)


# --- Cards -----------------------------------------------------------------------------

def slide(rng, seconds=0.16, up=1.0):
    """Paper over cloth: noise whose colour moves while it passes."""
    t = np.linspace(0, 1, round(seconds * SR))
    low, high = band(noise(seconds, rng), 900 * up, 2600 * up), band(noise(seconds, rng), 2600 * up, 6500 * up)
    return ends((low * (1 - t) + high * t) * np.sin(np.pi * t) ** 1.5, 0.004, 0.02)


def tap(rng):
    x = struck(210, 0.12, [(1, 1, 0.07), (1.9, 0.5, 0.04)], 0.001)
    x[:round(0.03 * SR)] += 0.6 * ends(band(noise(0.03, rng), 1200, 6000), 0.0005, 0.026)
    return x


@sound("effect")
def card(rng):
    """One card slides over the table and lands."""
    out = empty(0.5)
    put(out, slide(rng), 0, 0.5)
    put(out, tap(rng), 0.13, 0.9)
    return room(out, rng, 0.3, 0.1)


@sound("effect")
def deal(rng):
    """Thirteen quick cards, going round the table."""
    out = empty(1.1)
    for k in range(13):
        put(out, pan(slide(rng, 0.07, rng.uniform(0.9, 1.15)), 0.6 * np.sin(k * np.pi / 2)), k * 0.058, 0.5)
        put(out, pan(tap(rng), 0.6 * np.sin(k * np.pi / 2)), k * 0.058 + 0.05, 0.3)
    return room(out, rng, 0.3, 0.1)


@sound("effect")
def give(rng):
    """Three cards pushed to the next player."""
    out = empty(0.7)
    for k in range(3):
        put(out, pan(slide(rng, 0.2, 0.9 + 0.1 * k), -0.3 + 0.3 * k), k * 0.09, 0.6)
    return room(out, rng, 0.3, 0.1)


@sound("effect")
def gather(rng):
    """Four cards swept into one pile."""
    out = empty(0.8)
    put(out, slide(rng, 0.36, 0.8), 0, 0.6)
    for k in range(4):
        put(out, tap(rng), 0.26 + 0.035 * k, 0.35)
    return room(out, rng, 0.3, 0.1)


# --- Key moments of Hearts -------------------------------------------------------------

@sound("moment")
def queen_out(rng):
    """The queen of spades is on the table: a drum, two knocks on wood, a dark chord, and everybody draws a breath."""
    out = empty(2.0)
    t = times(1.2)
    fall = 70 + 45 * np.exp(-t / 0.05)
    put(out, np.sin(2 * np.pi * np.cumsum(fall) / SR) * 10 ** (-3 * t / 0.9) + 0.25 * band(noise(1.2, rng), 100, 900) * np.exp(-t / 0.04), 0, 0.45)
    for at, f in ((0.0, 930), (0.11, 780)):
        put(out, struck(f, 0.3, [(1, 1, 0.16), (1.47, 0.6, 0.1), (0.62, 0.5, 0.14)], 0.0008), at, 0.55)
    for note in (77, 80, 83):
        put(out, marimba(note, 1.2, 0.6), 0.09, 0.14)
    long = 0.5
    s = times(long) / long
    for where in (-0.7, -0.2, 0.3, 0.8):
        air = band(noise(long, rng), 700, 1500) * (1 - s) + band(noise(long, rng), 1600, 3600) * s
        put(out, pan(ends(air * s ** 0.7, 0.05, 0.05), where), 0.12 + rng.uniform(0, 0.05), 0.3)
    for note, where in ((53, -0.4), (56, 0.0), (59, 0.4)):
        put(out, pan(marimba(note + 12, 1.6, 0.8), where), 0.08, 0.42)
    return room(out, rng, 1.2, 0.25)


def wah(note, seconds, rng, slide_to=0.0, wobble=0.0):
    t = times(seconds)
    f = hz(note + slide_to * (t / seconds) ** 1.5) * (1 + wobble * np.sin(2 * np.pi * 5.5 * t) * np.minimum(1, t / 0.2))
    mouth = 350 + 850 * np.sin(np.pi * np.minimum(1, t / min(seconds, 0.42))) ** 1.3
    return ends(reed(f, mouth, seconds), 0.02, 0.08)


@sound("moment")
def queen(rng):
    """Somebody has to take her: a muted horn says wah, wah, wah and sinks."""
    out = empty(2.4)
    for at, note, long, sink, wobble in ((0, 62, 0.30, 0, 0), (0.34, 60.6, 0.30, 0, 0), (0.68, 59.0, 0.30, 0, 0), (1.02, 57.3, 1.0, -2.2, 0.018)):
        put(out, wah(note, long, rng, sink, wobble), at, 0.4)
    return room(out, rng, 0.7, 0.14)


def climb(note, to, seconds):
    """A trembling tone on its way up or down."""
    t = times(seconds)
    f = hz(note + (to - note) * t / seconds)
    phase = 2 * np.pi * np.cumsum(f) / SR
    tremble = 0.6 + 0.4 * np.sin(2 * np.pi * np.cumsum(np.linspace(7, 12, len(t))) / SR)
    return (np.sin(phase) + 0.3 * np.sin(2 * phase) + 0.12 * np.sin(3 * phase)) * tremble


@sound("moment")
def moon(rng):
    """All the points with one player: three trembling voices climb and stop in the air."""
    out = empty(2.2)
    for note, where in ((60, -0.4), (63, 0.0), (66, 0.4)):
        put(out, pan(ends(climb(note, note + 7, 1.5) * np.linspace(0.3, 1, round(1.5 * SR)), 0.05, 0.12), where), 0, 0.3)
    put(out, bell(85, 0.7), 1.48, 0.25)
    return room(out, rng, 1.0, 0.2)


@sound("moment")
def moon_broken(rng):
    """The same climb gives up: it slips down and leaks out like a balloon."""
    out = empty(2.2)
    for note, where in ((67, -0.3), (70, 0.3)):
        put(out, pan(ends(climb(note, note + 2, 0.4), 0.03, 0.03), where), 0, 0.3)
    t = times(1.0)
    f = hz(72 - 22 * t ** 0.8) * (1 + 0.05 * np.sin(2 * np.pi * 17 * t))
    put(out, ends(reed(f, 700 + 500 * (1 - t), 1.0) * (0.65 + 0.35 * np.sign(np.sin(2 * np.pi * np.cumsum(26 - 12 * t) / SR))), 0.02, 0.25), 0.42, 0.35)
    return room(band(out, None, 7000), rng, 0.6, 0.14)


@sound("moment")
def moon_done(rng):
    """All 26 points: a small brass fanfare with bells on top."""
    out = empty(2.8)
    for at, notes, long in ((0, (65, 69, 72), 0.16), (0.2, (65, 69, 72), 0.16), (0.4, (65, 69, 72), 0.16), (0.6, (70, 74, 77), 0.42), (1.06, (69, 72, 77, 81), 1.1)):
        for k, note in enumerate(notes):
            put(out, pan(ends(reed(hz(note) * (1 + 0.004 * np.sin(2 * np.pi * 5 * times(long))), 1500, long), 0.02, 0.09), -0.4 + 0.3 * k), at, 0.16)
    for k, note in enumerate((89, 93, 96)):
        put(out, pan(bell(note), 0.4 - 0.4 * k), 1.08 + 0.09 * k, 0.22)
    return room(out, rng, 1.0, 0.2)


@sound("moment")
def finish(rng):
    """The match is over, whoever won: a short happy ending and a shaken tambourine."""
    out = empty(2.8)
    for at, notes in ((0, (72,)), (0.17, (74,)), (0.34, (77,)), (0.51, (70, 74, 79)), (0.85, (72, 76, 79)), (1.19, (69, 72, 77, 84))):
        for k, note in enumerate(notes):
            put(out, pan(marimba(note, 1.3, 0.25) + 0.15 * bell(note, 1.3), -0.3 + 0.25 * k), at, 0.4)
    for k in range(9):
        jingle = band(noise(0.12, rng), 6000, 14000) * np.exp(-times(0.12) / 0.03)
        put(out, pan(ends(jingle, 0.002, 0.03), 0.3), 1.19 + 0.065 * k, 0.06 * (1 - k / 11))
    return room(out, rng, 1.0, 0.2)


# --- The island of snowmen -------------------------------------------------------------

def jingle(rng, size=1.0):
    """A handful of small round bells shaken once: high tones that are almost, but not quite, in tune."""
    out = empty(0.9)
    for k in range(7):
        f = rng.uniform(3000, 5200)
        x = struck(f, 0.7, [(1, 1, rng.uniform(0.25, 0.5)), (1.51, 0.5, 0.25), (2.2, 0.25, 0.15)], 0.001)
        put(out, pan(x, rng.uniform(-0.3, 0.3)), rng.uniform(0, 0.03), size / 7)
    return out


@sound("loop")
def snow(rng):
    """Wind muffled by snow, a stove that crackles, and now and then a sleigh far away."""
    length = 40.0
    n = round(length * SR)
    t = np.arange(n) / SR
    out = np.zeros((2, n))
    for side in range(2):
        gust = 0.55 + 0.3 * np.sin(2 * np.pi * (3 * t / length + side * 0.1)) + 0.15 * np.sin(2 * np.pi * 7 * t / length)
        out[side] = ring_noise(length, rng, 1.5, 90, 420) * 0.5 * gust + ring_noise(length, rng, 1.8, 40, 160) * 0.3
    # Wood cracks in small bunches; most cracks are tiny and a few are not.
    for start in np.sort(rng.uniform(0, length, 46)):
        for _ in range(rng.integers(1, 7)):
            crack = ends(band(noise(0.018, rng), 900, rng.uniform(3500, 8000)), 0.0005, 0.016)
            put(out, pan(crack, rng.uniform(0.15, 0.45)), start + rng.exponential(0.12), 0.25 * rng.pareto(2.5) ** 0.6, wrap=True)
    sleigh = np.zeros((2, n))
    for start, shakes in ((6.0, 9), (25.5, 11)):
        for k in range(shakes):
            size = np.sin(np.pi * (k + 1) / (shakes + 1))
            put(sleigh, jingle(rng), start + 0.42 * k, 0.5 * size * (1 if k % 2 == 0 else 0.6), wrap=True)
    return out + room(sleigh, rng, 1.6, 0.5, wrap=True)


@sound("effect")
def snow_step(rng):
    """A step in deep snow: many tiny grains break, first under the heel and then under the toes."""
    out = empty(0.45)
    for start, long, size in ((0, 0.13, 1.0), (0.12, 0.17, 0.75)):
        grains = noise(long, rng) * (rng.random(round(long * SR)) < 0.12)
        x = band(grains, 500, 3800) + 0.35 * band(noise(long, rng), 250, 900)
        put(out, ends(x, 0.012, long * 0.6), start, size)
    return out


@sound("effect")
def bells(rng):
    """Two shakes of a string of sleigh bells."""
    out = empty(1.3)
    put(out, jingle(rng), 0)
    put(out, jingle(rng), 0.21, 0.7)
    return room(out, rng, 0.8, 0.2)


# --- Day and night ---------------------------------------------------------------------

def gull(rng, seconds=0.5):
    """One cry: a reedy voice that jumps up and falls."""
    t = times(seconds) / seconds
    top = rng.uniform(1050, 1250)
    f = top * np.interp(t, [0, 0.12, 0.35, 1], [0.72, 1.0, 0.95, 0.62]) * (1 + 0.012 * np.sin(2 * np.pi * 31 * t * seconds))
    return ends(reed(f, 1900, seconds) * np.interp(t, [0, 0.1, 0.6, 1], [0.3, 1, 0.8, 0]), 0.02, 0.08)


@sound("loop")
def birds(rng):
    """Day: gulls far out over the water, and now and then a small bird in a palm tree."""
    length = 44.0
    out = np.zeros((2, round(length * SR)))
    for start, cries, where in ((3.0, 4, -0.6), (17.5, 3, 0.5), (31.0, 5, -0.1)):
        at = start
        for k in range(cries):
            long = rng.uniform(0.35, 0.6)
            put(out, pan(gull(rng, long), where + 0.08 * k), at, 0.5 * (1 - 0.13 * k), wrap=True)
            at += long + rng.uniform(0.1, 0.25)
    for start, where in ((9.5, 0.6), (12.2, 0.6), (24.8, -0.7), (27.0, -0.7), (40.3, 0.3)):
        for k in range(rng.integers(2, 5)):
            t = times(0.09)
            f = rng.uniform(2700, 3300) + 1300 * np.sin(np.pi * t / 0.09)
            put(out, pan(ends(np.sin(2 * np.pi * np.cumsum(f) / SR), 0.01, 0.04), where), start + 0.17 * k, 0.16, wrap=True)
    return room(out, rng, 1.8, 0.7, wrap=True)


@sound("loop")
def crickets(rng):
    """Night: six crickets, each with its own note, speed and place, that take rests."""
    length = 36.0
    out = np.zeros((2, round(length * SR)))
    for where in (-0.8, -0.45, -0.1, 0.2, 0.5, 0.85):
        f, period = rng.uniform(3700, 4800), length / rng.integers(52, 75)
        t = times(0.024)
        pulse = ends(np.sin(2 * np.pi * f * t) + 0.2 * np.sin(4 * np.pi * f * t), 0.008, 0.014)
        chirp = np.zeros(round(0.16 * SR))
        for k in range(4):
            at = round(0.036 * k * SR)
            chirp[at:at + len(pulse)] += pulse * (0.6 + 0.13 * k)
        rest, loud = rng.uniform(0, length), rng.uniform(0.4, 1)
        for k in range(round(length / period)):
            # It fades out and in once in every turn.
            awake = np.clip(1.6 * np.abs(np.sin(np.pi * (k * period - rest) / length)) - 0.35, 0, 1)
            put(out, pan(chirp, where), k * period + rng.uniform(0, 0.015), 0.3 * loud * awake, wrap=True)
    return room(out, rng, 0.8, 0.25, wrap=True)


# --- The islands -----------------------------------------------------------------------

@sound("loop")
def chimes(rng):
    """The island of Reversi: a wooden wind chime that a breeze reaches a few times."""
    length = 40.0
    out = np.zeros((2, round(length * SR)))
    for start, hits in ((2.0, 6), (11.5, 9), (22.0, 5), (30.5, 8)):
        at = start
        for _ in range(hits):
            note = rng.choice([72, 74, 77, 79, 81, 84])
            tube = struck(hz(note), 0.7, [(1, 1, 0.35), (2.76, 0.45, 0.15), (5.4, 0.15, 0.06)], 0.0015)
            put(out, pan(tube, rng.uniform(0.1, 0.6)), at, 0.35 * rng.uniform(0.35, 1), wrap=True)
            at += rng.exponential(0.28) + 0.05
    return room(out, rng, 1.0, 0.3, wrap=True)


@sound("loop")
def onsen(rng):
    """The island of hot springs: a thin stream of water and bubbles that rise in the pools."""
    length = 38.0
    n = round(length * SR)
    t = np.arange(n) / SR
    out = np.stack([ring_noise(length, rng, 0.8, 500, 3200) * (0.09 + 0.02 * np.sin(2 * np.pi * 5 * t / length + side)) for side in range(2)])
    for start in rng.uniform(0, length, 230):
        long = rng.uniform(0.04, 0.13)
        s = times(long)
        f = rng.uniform(280, 1100) * (1 + 1.4 * s / long * rng.uniform(0.2, 0.7))
        put(out, pan(ends(np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-3 * s / long), 0.004, 0.015), rng.uniform(-0.8, 0.8)), start, 0.22 * rng.uniform(0.2, 1) ** 1.5, wrap=True)
    return room(out, rng, 0.9, 0.25, wrap=True)


def babble(rng, seconds):
    """Somebody talks, but in no language: vowels of random colour with a voice's melody."""
    out = np.zeros(round(seconds * SR))
    voice, at = rng.uniform(115, 245), 0.0
    while at < seconds - 0.4:
        long = rng.uniform(0.09, 0.24)
        t = times(long)
        f = voice * (1 + 0.12 * rng.standard_normal() * t / long + rng.uniform(-0.08, 0.12))
        x = reed(f, rng.uniform(420, 1500), long) + 0.4 * reed(f, rng.uniform(1500, 2500), long)
        start = round(at * SR)
        out[start:start + len(x)] += ends(x, 0.025, 0.04)
        at += long + (rng.uniform(0.25, 0.9) if rng.random() < 0.18 else rng.uniform(0.0, 0.05))
    return out


@sound("loop")
def market(rng):
    """The island of the night market: a crowd without words, a hot pan and a ladle on a wok."""
    length = 42.0
    n = round(length * SR)
    crowd = np.zeros((2, n))
    for k in range(14):
        for start in (rng.uniform(0, length), rng.uniform(0, length)):
            put(crowd, pan(babble(rng, rng.uniform(5, 11)), rng.uniform(-0.9, 0.9)), start, 0.045 * rng.uniform(0.4, 1), wrap=True)
    out = room(crowd, rng, 0.9, 0.6, wrap=True)
    for start in (3.0, 17.0, 29.5):
        long = rng.uniform(4.5, 7)
        t = times(long)
        fry = band(noise(long, rng), 3000, 9000) * (0.5 + 0.5 * np.exp(-t / 0.7)) + 6 * band(noise(long, rng) * (rng.random(len(t)) < 0.0015), 1500, 8000)
        put(out, pan(ends(fry, 0.03, 1.2), 0.5), start, 0.10, wrap=True)
        for k in range(rng.integers(5, 9)):
            clank = struck(rng.uniform(1250, 1500), 0.4, [(1, 1, 0.3), (1.58, 0.7, 0.22), (2.41, 0.5, 0.16), (3.3, 0.25, 0.08)], 0.0008)
            put(out, pan(clank, 0.5), start + 0.8 + 0.42 * k + rng.uniform(0, 0.08), 0.09 * rng.uniform(0.4, 1), wrap=True)
    return out


# --- For films -------------------------------------------------------------------------

PARADE_BEAT = 60 / 128
PARADE_HARMONY = "F F Bb C F Dm Gm C Bb C Am Dm Gm C F C".split()
PARADE_TUNE = [
    [(0, 77, .5), (.5, 81, .5), (1, 84, 1), (2.5, 81, .5), (3, 84, 1)], [(0, 81, .5), (.5, 77, .5), (1, 72, 1), (2.5, 77, 1.5)],
    [(0, 74, .5), (.5, 77, .5), (1, 82, 1), (2.5, 81, .5), (3, 77, 1)], [(0, 79, 1), (1.5, 76, .5), (2, 79, 2)],
    [(0, 77, .5), (.5, 81, .5), (1, 84, 1), (2.5, 86, .5), (3, 84, 1)], [(0, 81, 1), (1.5, 77, .5), (2, 74, 2)],
    [(0, 82, .5), (.5, 81, .5), (1, 79, 1), (2.5, 74, .5), (3, 79, 1)], [(0, 76, .5), (.5, 77, .5), (1, 79, 2.5)],
    [(0, 86, 1), (1.5, 82, .5), (2, 77, 1), (3, 82, 1)], [(0, 84, 1), (1.5, 79, .5), (2, 76, 1), (3, 79, 1)],
    [(0, 84, .5), (.5, 81, .5), (1, 76, 1), (2.5, 81, 1.5)], [(0, 77, .5), (.5, 81, .5), (1, 86, 2)],
    [(0, 82, .5), (.5, 79, .5), (1, 74, 1), (2.5, 79, .5), (3, 82, 1)], [(0, 84, .5), (.5, 82, .5), (1, 79, 1), (2, 76, 1), (3, 79, 1)],
    [(0, 77, 1), (1.5, 81, .5), (2, 84, 1), (3, 89, 1)], [(0, 84, 1), (2, 72, .5), (2.5, 74, .5), (3, 76, 1)],
]


@sound("loop")
def parade(rng):
    """A lively own tune of 16 bars, exactly 30 seconds, for short films: marimba, strings, bass, claps and a whistle."""
    out = np.zeros((2, round(30.0 * SR)))
    strings = {note: [pluck(note, 0.5, rng, 0.6) for _ in range(4)] for note in sorted({note for name in set(PARADE_HARMONY) for note in CHORDS[name][1:]})}
    for number, (name, notes) in enumerate(zip(PARADE_HARMONY, PARADE_TUNE)):
        start = number * 4 * PARADE_BEAT
        low, *high = CHORDS[name]
        for beat, note, long in notes:
            put(out, pan(marimba(note, 0.8, 0.2), -0.2), start + beat * PARADE_BEAT, 0.38, wrap=True)
            if number >= 8:
                put(out, pan(flute(note, long * PARADE_BEAT), 0.3), start + beat * PARADE_BEAT, 0.07, wrap=True)
        for beat, note in ((0, low), (1.5, low), (2, low + (7 if low < 53 else -5)), (3.5, low)):
            t = times(0.32)
            put(out, ends(np.sin(2 * np.pi * hz(note) * t) + 0.3 * np.sin(4 * np.pi * hz(note) * t), 0.008, 0.12), start + beat * PARADE_BEAT, 0.2, wrap=True)
        for half in range(8):
            for k, note in enumerate(high if half % 2 == 0 else high[::-1]):
                put(out, pan(strings[note][rng.integers(4)], 0.4), start + half * PARADE_BEAT / 2 + 0.009 * k, 0.17 if half % 2 else 0.10, wrap=True)
            put(out, pan(ends(band(noise(0.05, rng), 6000, 12000), 0.004, 0.04), -0.5), start + half * PARADE_BEAT / 2, 0.03 if half % 2 else 0.018, wrap=True)
        for beat in (1, 3):
            for late in (0, 0.011, 0.023):
                put(out, pan(ends(band(noise(0.09, rng), 900, 3500), 0.001, 0.08), 0.1), start + beat * PARADE_BEAT + late, 0.09, wrap=True)
    return room(out, rng, 0.7, 0.13, wrap=True)


# --- Ninety-nine -----------------------------------------------------------------------

def breath(rng, long=0.45):
    """Several people draw in air at once."""
    out, s = empty(long + 0.2), times(long) / long
    for where in (-0.7, -0.2, 0.3, 0.8):
        air = band(noise(long, rng), 700, 1500) * (1 - s) + band(noise(long, rng), 1600, 3600) * s
        put(out, pan(ends(air * s ** 0.7, 0.05, 0.05), where), rng.uniform(0, 0.05), 0.4)
    return out


@sound("effect")
def gasp(rng):
    """The table holds its breath."""
    return room(breath(rng), rng, 0.4, 0.12)


@sound("effect")
def count(rng):
    """The number on the table goes up: two quick ticks. The page plays them higher the closer it is to 99."""
    out = empty(0.5)
    for at, size in ((0, 0.6), (0.07, 1)):
        put(out, struck(hz(77), 0.3, [(1, 1, 0.2), (2.0, 0.4, 0.12), (4.1, 0.2, 0.05)], 0.001), at, size)
    return room(out, rng, 0.3, 0.1)


@sound("moment")
def limit(rng):
    """Ninety-nine: a small gong and two notes that do not agree."""
    out = empty(1.8)
    put(out, struck(330, 1.6, [(1, 1, 1.3), (1.48, 0.7, 1.0), (2.09, 0.5, 0.7), (3.3, 0.25, 0.3)], 0.003), 0, 0.6)
    for note, where in ((77, -0.3), (78, 0.3)):
        put(out, pan(marimba(note, 0.9, 0.2), where), 0.12, 0.35)
    return room(out, rng, 1.0, 0.2)


@sound("effect")
def relief(rng):
    """Phew: air goes out and three notes walk down."""
    out = empty(1.1)
    s = times(0.7) / 0.7
    put(out, ends(band(noise(0.7, rng), 500, 2200) * np.sin(np.pi * s ** 0.5), 0.05, 0.2), 0, 0.25)
    for k, note in enumerate((81, 77, 72)):
        put(out, marimba(note, 0.6, 0.4), 0.1 + 0.13 * k, 0.4)
    return room(out, rng, 0.5, 0.15)


def wobble(low, high, seconds, speed, fade):
    """A spring: a tone that bends quickly up and down."""
    t = times(seconds)
    f = low + (high - low) * (0.5 + 0.5 * np.cos(2 * np.pi * speed * t)) * np.exp(-t / fade)
    phase = 2 * np.pi * np.cumsum(f) / SR
    return ends((np.sin(phase) + 0.35 * np.sin(2 * phase) + 0.15 * np.sin(3 * phase)) * np.exp(-t / (fade * 1.4)), 0.002, 0.05)


@sound("moment")
def bonk(rng):
    """The count hits somebody on the head: a hollow knock, then a spring, then they sit down."""
    out = empty(1.7)
    put(out, struck(620, 0.3, [(1, 1, 0.12), (1.52, 0.7, 0.08), (0.5, 0.6, 0.14)], 0.0008), 0, 1.0)
    put(out, wobble(260, 720, 0.8, 9, 0.35), 0.05, 0.45)
    put(out, band(noise(0.15, rng), 90, 900) * np.exp(-times(0.15) / 0.03), 0.87, 0.6)
    return room(out, rng, 0.6, 0.14)


@sound("effect")
def munch(rng):
    """Popcorn: three crunchy bites."""
    out = empty(1.0)
    for k in range(3):
        grains = noise(0.13, rng) * (rng.random(round(0.13 * SR)) < 0.06)
        put(out, ends(band(grains, 700, 5500), 0.002, 0.06), 0.27 * k, 1.0)
    return room(out, rng, 0.3, 0.08)


# --- Bluff -----------------------------------------------------------------------------

@sound("effect")
def call(rng):
    """Caught? Somebody bangs the table twice."""
    out = empty(0.8)
    for at, size in ((0, 0.7), (0.13, 1)):
        put(out, struck(240, 0.3, [(1, 1, 0.12), (2.3, 0.6, 0.07), (4.4, 0.3, 0.04)], 0.001), at, size)
        put(out, band(noise(0.06, rng), 500, 4000) * np.exp(-times(0.06) / 0.012), at, 0.4 * size)
    return room(out, rng, 0.5, 0.18)


@sound("effect")
def hush(rng):
    """A soft drum roll that grows until the verdict, the same for truth and lie."""
    long = 1.3
    out = empty(long + 0.2)
    at = 0.0
    while at < long:
        size = 0.25 + 0.75 * (at / long) ** 1.5
        hit = struck(190, 0.12, [(1, 1, 0.08), (1.6, 0.5, 0.05)], 0.001)
        hit[:round(0.05 * SR)] += 0.5 * band(noise(0.05, rng), 1200, 6000) * np.exp(-times(0.05) / 0.012)
        put(out, pan(hit, rng.uniform(-0.2, 0.2)), at, 0.5 * size * rng.uniform(0.8, 1))
        at += 0.055
    return room(out, rng, 0.4, 0.12)


@sound("moment")
def caught(rng):
    """The lie is out: a cymbal, and a voice without words that slips off a banana peel."""
    out = empty(1.9)
    put(out, band(noise(0.9, rng), 3000, 11000) * np.exp(-times(0.9) / 0.18), 0, 0.35)
    t = times(0.75)
    f = 620 - 380 * (t / 0.75) ** 0.7 + 25 * np.sin(2 * np.pi * 7 * t)
    put(out, ends(reed(f, 1500 - 700 * t / 0.75, 0.75), 0.01, 0.15), 0.1, 0.3)
    put(out, wobble(180, 380, 0.5, 11, 0.2), 0.88, 0.35)
    return room(out, rng, 0.6, 0.14)


@sound("moment")
def honest(rng):
    """It was the truth: two proud notes, then the caller's small and awkward one."""
    out = empty(2.0)
    for at, note in ((0, 77), (0.14, 84)):
        put(out, pan(marimba(note, 0.8, 0.2) + 0.25 * bell(note, 0.8), -0.2), at, 0.5)
    put(out, pan(wah(56, 0.35, rng, -1.5), 0.3), 0.75, 0.35)
    return room(out, rng, 0.8, 0.16)


@sound("moment")
def sly(rng):
    """Nobody noticed: a sneaky little walk on low wood, and a wink."""
    out = empty(1.7)
    for k, note in enumerate((60, 63, 61, 64)):
        put(out, pan(marimba(note + 12, 0.35, 0.1), -0.3 + 0.2 * k), 0.13 * k, 0.5)
    put(out, bell(91, 0.8), 0.66, 0.3)
    return room(out, rng, 0.6, 0.15)


# --- Football --------------------------------------------------------------------------

@sound("effect")
def kick(rng):
    """A foot meets a leather ball."""
    t = times(0.16)
    f = 130 + 260 * np.exp(-t / 0.018)
    out = empty(0.35)
    put(out, ends(np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-t / 0.04), 0.001, 0.04), 0, 1.0)
    put(out, band(noise(0.03, rng), 700, 3500) * np.exp(-times(0.03) / 0.007), 0, 0.6)
    return room(out, rng, 0.3, 0.1)


@sound("moment")
def whoosh(rng):
    """The foot misses: air, and nothing else; then the player lands on the seat of the trousers."""
    out = empty(1.3)
    s = np.linspace(0, 1, round(0.35 * SR))
    put(out, ends((band(noise(0.35, rng), 500, 1400) * (1 - s) + band(noise(0.35, rng), 1400, 4500) * s) * np.sin(np.pi * s) ** 2, 0.01, 0.05), 0, 0.8)
    put(out, wobble(200, 520, 0.45, 10, 0.18), 0.5, 0.5)
    return room(out, rng, 0.4, 0.1)


@sound("effect")
def boing(rng):
    """Two round characters bump into each other."""
    out = empty(0.7)
    put(out, wobble(240, 640, 0.5, 12, 0.18), 0, 0.8)
    return room(out, rng, 0.3, 0.1)


@sound("moment")
def clang(rng):
    """The post: a metal pipe that rings on."""
    out = empty(1.6)
    put(out, struck(540, 1.4, [(1, 1, 0.9), (2.76, 0.7, 0.6), (5.4, 0.4, 0.3), (8.9, 0.2, 0.12)], 0.001), 0, 0.7)
    return room(out, rng, 0.8, 0.18)


@sound("effect")
def thud(rng):
    """Gloves on a ball, or a tackle on grass."""
    out = empty(0.4)
    put(out, band(noise(0.18, rng), 120, 900) * np.exp(-times(0.18) / 0.035), 0, 1.0)
    put(out, struck(170, 0.15, [(1, 1, 0.09)], 0.002), 0, 0.6)
    return room(out, rng, 0.3, 0.1)


def blow(rng, blows, seconds):
    out = empty(seconds)
    for at, long in blows:
        t = times(long)
        f = 2350 + 90 * np.sign(np.sin(2 * np.pi * 38 * t))
        put(out, ends(np.sin(2 * np.pi * np.cumsum(f) / SR) * (0.75 + 0.25 * np.sin(2 * np.pi * 38 * t)) + 0.05 * band(noise(long, rng), 2000, 5000), 0.012, 0.05), at, 0.5)
    return room(out, rng, 0.8, 0.15)


@sound("effect")
def whistle(rng):
    """The referee starts the match: one short blow of a pea whistle."""
    return blow(rng, ((0, 0.28),), 0.7)


@sound("effect")
def whistle_long(rng):
    """The half or the match is over: two short blows and a long one."""
    return blow(rng, ((0, 0.13), (0.2, 0.13), (0.4, 0.75)), 1.6)


@sound("effect")
def laugh(rng):
    """The stands laugh kindly: eight small voices without words."""
    out = empty(1.7)
    for _ in range(8):
        base, start, where = rng.uniform(230, 480), rng.uniform(0, 0.2), rng.uniform(-0.8, 0.8)
        for k in range(rng.integers(5, 8)):
            t = times(0.11)
            f = base * (1.12 - 0.05 * k) * (1 - 0.25 * t / 0.11)
            put(out, pan(ends(reed(f, 1050, 0.11), 0.015, 0.05), where), start + 0.155 * k, 0.12 * (1 - 0.09 * k))
    return room(out, rng, 0.7, 0.2)


@sound("moment")
def cheer(rng):
    """A goal: a small crowd without words, clapping, and three notes on top."""
    out = empty(3.0)
    for _ in range(22):
        long, start = rng.uniform(0.9, 1.7), rng.uniform(0, 0.25)
        t = times(long)
        base = rng.uniform(170, 420)
        f = base * (1 + 0.35 * np.minimum(1, t / 0.3) - 0.25 * (t / long) ** 2) * (1 + 0.015 * np.sin(2 * np.pi * rng.uniform(4, 7) * t))
        put(out, pan(ends(reed(f, rng.uniform(700, 1300), long), 0.08, 0.4), rng.uniform(-0.9, 0.9)), start, 0.05)
    for _ in range(70):
        at = 0.3 + 2.1 * rng.random()
        put(out, pan(band(noise(0.03, rng), 900, 4200) * np.exp(-times(0.03) / 0.006), rng.uniform(-0.9, 0.9)), at, 0.22 * (1 - at / 3))
    for k, note in enumerate((77, 81, 84)):
        put(out, marimba(note, 1.0, 0.2) + 0.2 * bell(note, 1.0), 0.1 + 0.12 * k, 0.3)
    return room(out, rng, 0.9, 0.2)


# --- The battle of bubbles -------------------------------------------------------------

def drop(low, high, seconds):
    """A bubble in water: a tone that slides up while it dies away."""
    t = times(seconds)
    f = low + (high - low) * (t / seconds) ** 1.5
    return ends(np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-3 * t / seconds), 0.003, 0.02)


@sound("effect")
def ting(rng):
    """Somebody picks a character: one small, short bell."""
    out = empty(0.4)
    put(out, struck(hz(89), 0.3, [(1, 1, 0.22), (2.76, 0.2, 0.08)], 0.002), 0, 1.0)
    return room(out, rng, 0.3, 0.1)


@sound("effect")
def blub(rng):
    """Somebody blows a bubble."""
    out = empty(0.4)
    put(out, drop(330, 900, 0.14), 0, 1.0)
    put(out, drop(480, 1100, 0.08), 0.09, 0.4)
    return room(out, rng, 0.3, 0.12)


@sound("effect")
def bubble(rng):
    """A character is caught in a bubble: it closes with a round, wet pop and a clear note."""
    out = empty(0.8)
    put(out, drop(260, 1500, 0.09), 0, 0.9)
    put(out, band(noise(0.02, rng), 1500, 6000) * np.exp(-times(0.02) / 0.004), 0.08, 0.3)
    put(out, marimba(77, 0.6, 0.6), 0.08, 0.5)
    return room(out, rng, 0.5, 0.18)


@sound("effect")
def flag(rng):
    """A flag changes hands: cloth in the wind and two notes."""
    out = empty(1.0)
    t = times(0.4)
    put(out, ends(band(noise(0.4, rng), 200, 1600) * np.abs(np.sin(2 * np.pi * 8 * t)) ** 2 * np.exp(-t / 0.25), 0.01, 0.1), 0, 0.5)
    for k, note in enumerate((72, 79)):
        put(out, marimba(note, 0.6, 0.3), 0.08 + 0.12 * k, 0.5)
    return room(out, rng, 0.5, 0.15)
