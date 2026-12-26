"""The places of the park and what residents do there. PARK.md lists them all; the ones made so far are here."""
import numpy as np

from sounds import empty, sound
from synth import SR, band, curve, ends, marimba, noise, pan, put, ring_noise, room, struck, times


def drop(rng, low, high, long):
    """One bubble or drop: a short tone that rises while the air in it gets less."""
    t = times(long)
    f = rng.uniform(low, high) * (1 + rng.uniform(0.2, 0.9) * t / long)
    return ends(np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-3.5 * t / long), 0.002, long * 0.3)


def lap(rng, long=0.9, bright=1.0):
    """A small wave slaps a pile and runs off it."""
    t = times(long)
    x = band(noise(long, rng), 280, 1500 * bright) * np.minimum(1, t / 0.05) * np.exp(-t / (0.28 * long))
    x += 0.5 * band(noise(long, rng), 1500, 5200 * bright) * np.minimum(1, t / 0.12) * np.exp(-t / (0.2 * long))
    for at in rng.uniform(0.05, long * 0.6, 3):
        blip = drop(rng, 230, 620, rng.uniform(0.05, 0.12))
        start = round(at * SR)
        x[start:start + len(blip)] += 0.5 * blip[:len(x) - start]
    return ends(x, 0.01, 0.2)


def creak(rng, long, low=26, high=48):
    """Wood or rope under strain sticks and slips: a row of tiny knocks that speeds up, heard through a beam."""
    n = round(long * SR)
    t = np.linspace(0, 1, n)
    turns = np.cumsum((low + (high - low) * np.sin(np.pi * t) ** 0.7) * (1 + 0.05 * band(rng.standard_normal(n), high=12) * 40)) / SR
    knocks = np.diff(np.floor(turns), prepend=0) * rng.uniform(0.5, 1, n)
    x = sum(size * band(knocks, f * 0.93, f * 1.07) for f, size in ((390, 1), (840, 0.9), (1420, 0.6), (2300, 0.3)))
    return ends(x / np.abs(x).max() * np.sin(np.pi * t) ** 0.6, 0.02, 0.05)


def irregular(rng, length, count, tail):
    """Moments in a loop with no two gaps alike. The last one is over, `tail` seconds long, before the loop turns."""
    while True:
        gaps = np.linspace(0.4, 1.6, count - 1)
        gaps += rng.uniform(-0.2, 0.2, count - 1) * (gaps[1] - gaps[0])
        rng.shuffle(gaps)
        first = rng.uniform(1.1, 2.3)
        at = first + np.insert(np.cumsum(gaps), 0, 0) * (length - tail - first) / gaps.sum()
        # The gap over the turn of the loop has to differ from the others too.
        if np.abs(np.diff(at) - (length - at[-1] + first)).min() > min(0.25, 0.3 * np.ptp(np.diff(at)) / (count - 2)):
            return at


def drift(length, rng, turns):
    """A slow line between 0 and 1 that never does the same thing twice in a loop and ends where it began."""
    t = times(length) / length
    x = sum(rng.normal() * np.sin(2 * np.pi * (k * t + rng.random())) for k in range(1, turns + 1))
    return (x - x.min()) / (x.max() - x.min())


def wind(length, rng, gust, low, high, air):
    """Moving air from `low` to `high`. A gust makes it louder and also brighter; `air` is how much hiss it has at most."""
    out = np.zeros((2, len(gust)))
    for side in range(2):
        here = np.roll(gust, round(0.3 * side * SR))
        torn = np.clip(1 + 0.22 * ring_noise(length, rng, 0, 0.7, 4), 0.3, 1.8)
        middle = (low * high) ** 0.5
        out[side] = torn * (ring_noise(length, rng, 1.2, low, middle) * (0.35 + 0.65 * here) + ring_noise(length, rng, 1.0, middle, high) * (0.12 + 0.88 * here ** 1.5)
                            + air * ring_noise(length, rng, 0.6, high, 2.2 * high) * here ** 2)
    return out


def surge(rng, long, rise, low, high, order=2):
    """Water on the move: it swells for `rise` seconds and then thins out."""
    t = times(long)
    shape = np.where(t < rise, np.sin(np.pi / 2 * np.minimum(1, t / rise)) ** 2, np.exp(-(t - rise) / ((long - rise) * 0.3)))
    return ends(band(noise(long, rng), low, high, order) * shape, 0.01, min(0.6, long * 0.3))


def glass(rng, low, high, fade=0.2):
    """Two small things of glass touch."""
    return struck(rng.uniform(low, high), fade * 1.6, [(1, 1, fade), (2.32, 0.5, fade * 0.6), (4.25, 0.18, fade * 0.3)], 0.0012)


def cloth(rng, long, low=700, high=3600):
    """Fabric rubs on itself, in small uneven pulls."""
    pulls = np.abs(band(rng.standard_normal(round(long * SR)), high=14))
    return ends(band(noise(long, rng), low, high) * (0.25 + pulls / pulls.max()) * np.sin(np.pi * times(long) / long) ** 0.7, 0.01, 0.06)


# --- Places ----------------------------------------------------------------------------

@sound("loop")
def pier(rng):
    """Under the boards of a pier: water moves between the piles, wood and rope creak, a buoy rings far out."""
    length = 36.0
    n = round(length * SR)
    t = np.arange(n) / SR
    out = np.zeros((2, n))
    for side in range(2):
        breath = 0.65 + 0.35 * np.sin(2 * np.pi * (5 * t / length + 0.12 * side)) * np.sin(2 * np.pi * 2 * t / length + 1)
        out[side] = 0.045 * ring_noise(length, rng, 1.2, 180, 1300) * breath + 0.012 * ring_noise(length, rng, 0.6, 1200, 5000) * breath
    at = 0.3
    while at < length - 0.6:
        put(out, pan(lap(rng, rng.uniform(0.6, 1.2), rng.uniform(0.7, 1.1)), rng.uniform(-0.7, 0.7)), at, 0.36 * rng.uniform(0.35, 1), wrap=True)
        at += rng.uniform(0.7, 2.1)
    for at, where in ((3.4, -0.5), (9.8, 0.4), (17.1, -0.2), (24.6, 0.6), (31.2, -0.6)):
        put(out, pan(creak(rng, rng.uniform(0.5, 1.1)), where), at, 0.10 * rng.uniform(0.7, 1), wrap=True)
    for at in (6.2, 7.5, 20.4, 28.0, 29.6):
        buoy = struck(587, 2.6, [(1, 1, 2.2), (2.41, 0.5, 1.3), (3.9, 0.25, 0.7), (0.5, 0.3, 2.4)], 0.004)
        put(out, pan(buoy, 0.55), at + rng.uniform(0, 0.2), 0.022 * rng.uniform(0.6, 1), wrap=True)
    return room(out, rng, 0.7, 0.14, wrap=True)


@sound("loop")
def plaza(rng):
    """A stone square with a fountain: a column of water falls back into its basin, and now and then a flag moves."""
    length = 32.0
    n = round(length * SR)
    t = np.arange(n) / SR
    out = np.zeros((2, n))
    for side in range(2):
        # The column never stands quite still.
        sway = 1 + 0.12 * np.sin(2 * np.pi * (7 * t / length + 0.1 * side)) + 0.08 * np.sin(2 * np.pi * 19 * t / length + side)
        out[side] = sway * (0.05 * ring_noise(length, rng, 0.9, 420, 2400) + 0.028 * ring_noise(length, rng, 0.3, 2200, 7500))
    for start in rng.uniform(0, length, 620):
        put(out, pan(drop(rng, 900, 3000, rng.uniform(0.02, 0.06)), rng.uniform(-0.6, 0.6)), start, 0.075 * rng.uniform(0.15, 1) ** 1.6, wrap=True)
    for start in rng.uniform(0, length, 110):
        put(out, pan(drop(rng, 260, 620, rng.uniform(0.06, 0.14)), rng.uniform(-0.4, 0.4)), start, 0.085 * rng.uniform(0.3, 1), wrap=True)
    for start in (5.5, 14.2, 25.8):
        long = rng.uniform(1.3, 2.0)
        s = times(long)
        flutter = np.abs(np.sin(2 * np.pi * np.cumsum(4.5 + 3 * np.sin(np.pi * s / long)) / SR)) ** 4
        put(out, pan(ends(band(noise(long, rng), 220, 1600) * flutter * np.sin(np.pi * s / long), 0.05, 0.2), 0.7), start, 0.10, wrap=True)
    return room(out, rng, 1.3, 0.2, wrap=True)


@sound("loop")
def promenade(rng):
    """A path along the sea wall: a fresh wind in gusts, and waves that slap the wall under the railing and spray."""
    length = 47.0
    out = 0.055 * wind(length, rng, drift(length, rng, 9), 220, 2600, 0.25)
    for at in irregular(rng, length, 10, 3.0):
        size, where = rng.uniform(0.5, 1), rng.uniform(-0.6, 0.6)
        put(out, pan(surge(rng, 1.4, 0.10, 240, 1300), where), at, 0.36 * size, wrap=True)
        put(out, pan(surge(rng, 2.4, 0.35, 1100, 4800), where * 0.6), at + 0.06, 0.24 * size, wrap=True)
        for wait in rng.uniform(0.5, 1.9, 12):
            put(out, pan(drop(rng, 700, 2000, rng.uniform(0.02, 0.05)), where + rng.uniform(-0.3, 0.3)), at + wait, 0.07 * size * rng.uniform(0.2, 1), wrap=True)
    for at in irregular(rng, length, 17, 1.2):
        put(out, pan(lap(rng, rng.uniform(0.6, 1.0)), rng.uniform(-0.8, 0.8)), at, 0.13 * rng.uniform(0.4, 1), wrap=True)
    return room(out, rng, 0.5, 0.08, wrap=True)


@sound("loop")
def arch(rng):
    """Under the big arch: a mild wind, and strings of glass lamps that touch in small bunches when it reaches them."""
    length = 43.0
    out = 0.022 * wind(length, rng, 0.25 + 0.75 * drift(length, rng, 7), 260, 1700, 0.15)
    lamps = np.zeros((2, out.shape[1]))
    for at in irregular(rng, length, 13, 2.6):
        where = rng.uniform(-0.7, 0.7)
        put(out, pan(surge(rng, 2.2, 0.8, 350, 1900), where), max(0.1, at - 0.5), 0.05, wrap=True)
        for _ in range(rng.integers(2, 7)):
            touch = glass(rng, 1050, 2500, rng.uniform(0.14, 0.34))
            put(lamps, pan(touch, np.clip(where + rng.uniform(-0.25, 0.25), -1, 1)), at, 0.10 * rng.uniform(0.25, 1), wrap=True)
            at += 0.05 + rng.exponential(0.16)
    return out + room(lamps, rng, 0.9, 0.3, wrap=True)


@sound("loop")
def belltower(rng):
    """High in the tower: thin wind around the top, and inside a train of wooden gears that turns a little, slows down and rests."""
    length = 49.0
    out = 0.022 * wind(length, rng, 0.2 + 0.8 * drift(length, rng, 8), 380, 2400, 0.2)
    gears = np.zeros((2, out.shape[1]))
    for at in irregular(rng, length, 9, 4.0):
        teeth, where, wait = rng.integers(6, 12), rng.uniform(-0.35, 0.35), rng.uniform(0.09, 0.13)
        put(gears, pan(creak(rng, rng.uniform(0.7, 1.2), 18, 34), where), at, 0.133, wrap=True)
        for k in range(teeth):
            tooth = struck(rng.uniform(0.96, 1.04), 0.16, [(310, 0.7, 0.09), (740, 1, 0.07), (1630, 0.5, 0.045), (2750, 0.2, 0.025)], 0.0012)
            put(gears, pan(tooth, where), at, 0.209 * rng.uniform(0.5, 1) * np.sin(np.pi * (k + 1) / (teeth + 1)) ** 0.5, wrap=True)
            at += wait * rng.uniform(0.85, 1.15)
            wait *= rng.uniform(1.03, 1.12)
        put(gears, pan(struck(1, 0.4, [(182, 1, 0.25), (415, 0.8, 0.18), (930, 0.4, 0.1)], 0.002), where), at, 0.209, wrap=True)
    return out + room(gears, rng, 1.5, 0.35, wrap=True)


def paper(rng, long):
    """The free end of a slip of paper flaps: a flutter of uneven speed, crisp at each turn."""
    t = times(long)
    n = len(t)
    turns = np.cumsum(rng.uniform(7, 13) * (1 + 0.35 * np.sin(2 * np.pi * (rng.random() + t / long)) + 6 * band(rng.standard_normal(n), high=6))) / SR
    flap = np.abs(np.sin(np.pi * turns)) ** 5
    crisp = noise(long, rng) * (rng.random(n) < 0.04) * 2.5
    x = band(noise(long, rng), 1100, 4200) * (0.12 + flap) + band(crisp, 1500, 6000) * (0.1 + flap)
    return ends(x * np.sin(np.pi * t / long) ** 0.8, 0.02, 0.1)


@sound("loop")
def notes(rng):
    """A wall full of paper notes: a light breeze goes along it, and slips of paper flutter, here one, there a few."""
    length = 41.0
    out = 0.012 * wind(length, rng, 0.2 + 0.8 * drift(length, rng, 8), 300, 1800, 0.1)
    for at in irregular(rng, length, 15, 3.0):
        where = rng.uniform(-0.8, 0.8)
        for k in range(rng.integers(1, 5)):
            put(out, pan(paper(rng, rng.uniform(0.35, 1.3)), np.clip(where + 0.2 * k, -1, 1)), at, 0.11 * rng.uniform(0.35, 1), wrap=True)
            at += rng.uniform(0.08, 0.4)
    return room(out, rng, 0.4, 0.1, wrap=True)


def mixer(rng, long):
    """A blender behind the counter: the motor runs up, fruit and ice tumble in it, and it runs down again."""
    t = times(long)
    speed = np.interp(t, [0, 0.45, long - 0.5, long], [0.35, 1, 1.04, 0.4]) * (1 + 0.012 * band(rng.standard_normal(len(t)), high=5) * 60)
    turn = 2 * np.pi * np.cumsum(168 * speed) / SR
    motor = sum(np.sin(k * turn + k * k) / k ** 1.1 for k in range(1, 9))
    tumble = np.abs(band(rng.standard_normal(len(t)), high=11))
    x = 0.16 * motor + band(noise(long, rng), 450, 2600) * (0.35 + 1.1 * tumble / tumble.max())
    return ends(band(x, None, 3200) * np.interp(t, [0, 0.4, long - 0.45, long], [0.2, 1, 1, 0.1]), 0.05, 0.25)


@sound("loop")
def juicebar(rng):
    """A juice bar in the open: ice drops into glasses, glasses touch, juice is poured, and twice the blender runs behind the counter."""
    length = 39.0
    out = 0.013 * wind(length, rng, 0.3 + 0.7 * drift(length, rng, 6), 300, 2200, 0.1)
    for at, long in ((8.3, 2.7), (26.9, 1.9)):
        put(out, pan(mixer(rng, long), 0.35), at, 0.06, wrap=True)
    for at in irregular(rng, length, 11, 1.8):
        where = rng.uniform(-0.6, 0.5)
        for _ in range(rng.integers(2, 6)):
            put(out, pan(glass(rng, 2000, 3100, rng.uniform(0.08, 0.16)), where), at, 0.085 * rng.uniform(0.3, 1), wrap=True)
            put(out, pan(struck(rng.uniform(620, 900), 0.09, [(1, 1, 0.05), (1.7, 0.5, 0.03)], 0.001), where), at, 0.07 * rng.uniform(0.3, 1), wrap=True)
            at += 0.05 + rng.exponential(0.11)
    for at in irregular(rng, length, 6, 2.5):
        put(out, pan(glass(rng, 1250, 1750, 0.32), rng.uniform(-0.5, 0.5)), at, 0.07 * rng.uniform(0.5, 1), wrap=True)
    for at in irregular(rng, length, 4, 3.5):
        long, where = rng.uniform(1.0, 1.7), rng.uniform(-0.4, 0.3)
        for wait in np.sort(rng.uniform(0, long, 75)):
            up = 1 + 0.7 * wait / long
            put(out, pan(drop(rng, 420 * up, 800 * up, rng.uniform(0.02, 0.06)), where), at + wait, 0.07 * rng.uniform(0.2, 1) * np.sin(np.pi * wait / long) ** 0.4, wrap=True)
    return room(out, rng, 0.5, 0.12, wrap=True)


@sound("loop")
def beach(rng):
    """Small waves run up the sand: each one rolls in, turns into fizzing foam and sinks away between the grains."""
    length = 46.0
    out = np.stack([0.026 * ring_noise(length, rng, 0.8, 350, 2600) * (0.5 + drift(length, rng, 9)) for _ in range(2)])
    for at in irregular(rng, length, 12, 4.4):
        size, where, rise = rng.uniform(0.45, 1), rng.uniform(-0.5, 0.5), rng.uniform(1.0, 1.7)
        put(out, pan(surge(rng, rise + 1.6, rise, 380, 1700), where), at, 0.26 * size, wrap=True)
        put(out, pan(surge(rng, rise + 2.6, rise + 0.35, 1500, 5200), where * 0.5), at, 0.17 * size, wrap=True)
        for wait in rise + rng.exponential(0.8, 130):
            if wait < 4.3:
                put(out, pan(drop(rng, 1500, 4200, rng.uniform(0.008, 0.022)), np.clip(where + rng.uniform(-0.6, 0.6), -1, 1)), at + wait, 0.045 * size * rng.uniform(0.2, 1), wrap=True)
    return out


@sound("loop")
def cliff(rng):
    """On top of a cliff: far below a big wave breaks on the rocks, its spray falls back, and the wind comes up the wall."""
    length = 51.0
    out = 0.045 * wind(length, rng, drift(length, rng, 8), 100, 800, 0.05)
    breakers = np.zeros((2, out.shape[1]))
    for at in irregular(rng, length, 8, 6.0):
        size, where = rng.uniform(0.6, 1), rng.uniform(-0.4, 0.4)
        put(breakers, pan(surge(rng, 4.0, 1.1, 110, 420), where), at, 0.42 * size, wrap=True)
        put(breakers, pan(surge(rng, 4.8, 1.4, 340, 1100), -where * 0.5), at + 0.1, 0.30 * size, wrap=True)
        put(breakers, pan(surge(rng, 5.4, 1.9, 1600, 4200), where * 0.5), at + 0.25, 0.03 * size, wrap=True)
    return out + room(breakers, rng, 1.6, 0.3, wrap=True)


@sound("loop")
def jail(rng):
    """A small stone cell: water drips and echoes, and now and then an iron bar gives a dull ring."""
    length = 45.0
    out = np.stack([0.012 * ring_noise(length, rng, 1.0, 260, 1500) * (0.7 + 0.3 * drift(length, rng, 5)) for _ in range(2)])
    cell = np.zeros((2, out.shape[1]))
    for at in irregular(rng, length, 19, 2.6):
        size, where = rng.uniform(0.45, 0.95), rng.choice([-0.5, 0.1, 0.45])
        put(cell, pan(drop(rng, 750, 1500, rng.uniform(0.05, 0.09)), where), at, 0.13 * size, wrap=True)
        put(cell, pan(drop(rng, 1400, 2600, 0.03), where), at + rng.uniform(0.05, 0.11), 0.06 * size, wrap=True)
    for at in irregular(rng, length, 4, 7.0):
        bar = struck(rng.uniform(395, 440), 1.6, [(1, 0.6, 0.9), (2.76, 1, 0.7), (5.4, 0.3, 0.3), (0.51, 0.4, 0.5)], 0.004)
        put(cell, pan(bar, rng.uniform(-0.5, 0.5)), at, 0.045 * rng.uniform(0.6, 1), wrap=True)
    return out + room(cell, rng, 2.2, 0.8, wrap=True)


@sound("loop")
def crowd_walk(rng):
    """Many people walk, none of them to be made out: the soft steps of sixteen, each at a pace of their own that wanders."""
    length = 37.0
    out = np.zeros((2, round(length * SR)))
    for _ in range(16):
        pace, where, size = rng.uniform(0.44, 0.62), rng.uniform(-0.9, 0.9), rng.uniform(0.4, 1)
        near, low, high = drift(length, rng, 4), rng.uniform(260, 520), rng.uniform(1500, 3000)
        at = rng.uniform(0, pace)
        while at < length:
            for wait, hard in ((0, 1), (rng.uniform(0.07, 0.11), 0.6)):
                sole = band(noise(0.12, rng), low, high) * np.exp(-times(0.12) / rng.uniform(0.014, 0.03))
                put(out, pan(ends(sole, 0.012, 0.04), where), at + wait, 0.25 * size * hard * (0.25 + 0.75 * near[round(at * SR) % len(near)]) * rng.uniform(0.6, 1), wrap=True)
            at += pace * rng.uniform(0.86, 1.14)
    return room(out, rng, 0.7, 0.4, wrap=True)


# --- What residents do -----------------------------------------------------------------

def foot(rng, parts, scuff, long=0.3):
    """Heel, then toes. `parts` ring like the ground, `scuff` is the (low, high, size) of the sole on it."""
    out = np.zeros(round(long * SR))
    low, high, size = scuff
    for at, hard in ((0.0, 1.0), (0.085, 0.55)):
        x = hard * struck(1, long - at, parts, 0.0015)
        rub = ends(band(noise(0.05, rng), low, high), 0.002, 0.04)
        x[:len(rub)] += hard * size * rub
        out[-len(x):] += x
    return ends(out, 0.001, 0.05)


@sound("effect")
def step_wood(rng):
    """A step on the boards of a pier, hollow because there is only water under them."""
    return pan(foot(rng, [(128, 1, 0.13), (287, 0.8, 0.11), (512, 0.5, 0.07), (905, 0.25, 0.04)], (700, 3800, 0.3)))


@sound("effect")
def step_stone(rng):
    """A step on paving stones: short and dry, mostly the sole."""
    return pan(foot(rng, [(96, 0.5, 0.05), (1240, 0.22, 0.02), (2150, 0.14, 0.015)], (1300, 6500, 0.9), 0.22))


@sound("effect")
def boat_land(rng):
    """A small boat comes in: water runs ahead of the bow, the hull bumps the pier, and somebody hops onto the boards."""
    out = empty(2.6)
    wash = band(noise(1.3, rng), 350, 2600) * curve(1.3, (0, 0), (0.55, 1), (0.75, 0.55), (1.3, 0))
    put(out, pan(ends(wash, 0.05, 0.3), -0.25), 0, 0.30)
    put(out, pan(struck(1, 0.5, [(92, 1, 0.22), (171, 0.8, 0.16), (334, 0.6, 0.10), (610, 0.3, 0.05)], 0.004), -0.1), 0.72, 0.62)
    put(out, pan(lap(rng, 0.9), -0.3), 0.80, 0.30)
    put(out, pan(creak(rng, 0.42, 30, 55), 0.1), 1.02, 0.12)
    for at, size in ((1.62, 1.0), (1.71, 0.7)):
        put(out, pan(foot(rng, [(118, 1, 0.16), (263, 0.8, 0.12), (498, 0.45, 0.07)], (600, 3400, 0.35)), 0.15), at, 0.7 * size)
    return room(out, rng, 0.5, 0.08) * curve(2.6, (0, 1), (2.3, 1), (2.6, 0))


@sound("effect")
def drink(rng):
    """A cold drink is handed over: it is poured, the ice knocks on the glass, and two gulps follow."""
    out = empty(2.1)
    clink = lambda f: struck(f, 0.35, [(1, 1, 0.20), (2.32, 0.6, 0.12), (4.25, 0.3, 0.06)], 0.0008)
    # A glass that fills up sounds higher and higher.
    long = 0.85
    t = times(long)
    pour = np.zeros(len(t))
    for at in np.sort(rng.uniform(0, long - 0.09, 70)):
        blip = drop(rng, 420 + 700 * at / long, 640 + 900 * at / long, rng.uniform(0.02, 0.07))
        start = round(at * SR)
        pour[start:start + len(blip)] += blip * rng.uniform(0.3, 1)
    pour += 0.22 * band(noise(long, rng), 900, 4200) * np.sin(np.pi * t / long) ** 0.5
    put(out, pan(ends(pour, 0.04, 0.1), -0.1), 0.05, 0.20)
    for at, f, size in ((0.0, 2350, 0.8), (0.42, 2780, 0.45), (0.93, 2510, 1.0), (1.02, 3010, 0.6)):
        put(out, pan(clink(f * rng.uniform(0.98, 1.02)), rng.uniform(-0.2, 0.3)), at, 0.16 * size)
    for at in (1.32, 1.62):
        s = times(0.16)
        turn = 2 * np.pi * np.cumsum(np.interp(s, [0, 0.06, 0.16], [210, 430, 250])) / SR
        put(out, ends(np.sin(turn) + 0.35 * np.sin(2 * turn), 0.02, 0.08), at, 0.32)
    return out * curve(2.1, (0, 1), (1.95, 1), (2.1, 0))


def grit(rng, long, thick, low, high):
    """Many small grains move against each other; `thick` is the share of the time that has one."""
    grains = noise(long, rng) * (rng.random(round(long * SR)) < thick)
    return ends(band(grains, low, high), 0.01, long * 0.6) / max(thick, 0.01) ** 0.5


@sound("effect")
def step_grass(rng):
    """A step in short grass: the blades brush along the shoe, the ground under them is soft."""
    out = empty(0.36)
    for at, long, size in ((0, 0.15, 1.0), (0.11, 0.2, 0.7)):
        put(out, cloth(rng, long, 800, 3200), at, 0.9 * size)
        put(out, grit(rng, long, 0.01, 1500, 4500), at, 0.25 * size)
        put(out, ends(band(noise(0.09, rng), 110, 420), 0.006, 0.07), at, 0.5 * size)
    return out


@sound("effect")
def step_sand(rng):
    """A step in dry sand: the heel sinks in with a dull push, then the grains slide back."""
    out = empty(0.42)
    put(out, ends(band(noise(0.13, rng), 160, 700), 0.012, 0.09), 0, 0.8)
    put(out, grit(rng, 0.17, 0.3, 700, 2600), 0, 0.8)
    put(out, grit(rng, 0.26, 0.4, 1100, 3600), 0.13, 0.5)
    return out


@sound("effect")
def step_rock(rng):
    """A step on bare rock: hard and short, and a few loose crumbs roll away."""
    out = empty(0.34)
    put(out, foot(rng, [(140, 0.5, 0.05), (690, 0.5, 0.03), (1580, 0.35, 0.02), (2700, 0.15, 0.012)], (900, 4200, 0.8), 0.24), 0)
    for at in rng.uniform(0.05, 0.27, 7):
        put(out, pan(struck(rng.uniform(1700, 3300), 0.03, [(1, 1, 0.018), (1.6, 0.5, 0.01)], 0.0008), rng.uniform(-0.3, 0.3)), at, 0.22 * rng.uniform(0.3, 1))
    return out * curve(0.34, (0, 1), (0.3, 1), (0.34, 0))


@sound("effect")
def step_ice(rng):
    """A careful step on a frozen lake: a small glassy tick, the hollow plate under it, and a short slip of the sole."""
    out = empty(0.4)
    put(out, foot(rng, [(236, 0.8, 0.10), (610, 0.5, 0.08), (1930, 0.3, 0.05), (3170, 0.12, 0.03)], (1500, 4500, 0.3), 0.3), 0)
    slip = band(noise(0.2, rng), 1800, 5000) * np.sin(np.pi * times(0.2) / 0.2) ** 1.5
    put(out, ends(slip, 0.02, 0.06), 0.12, 0.16)
    return room(out, rng, 0.25, 0.12) * curve(0.4, (0, 1), (0.33, 1), (0.4, 0))


@sound("effect")
def boat_leave(rng):
    """A boat goes: a foot pushes off from the board, the hull rubs along the pier, and an oar dips in and pulls."""
    out = empty(2.8)
    put(out, pan(foot(rng, [(118, 1, 0.18), (263, 0.8, 0.13), (498, 0.5, 0.08), (880, 0.2, 0.05)], (600, 3400, 0.35), 0.4), 0.15), 0, 0.8)
    put(out, pan(creak(rng, 0.5, 24, 44), 0.05), 0.30, 0.12)
    put(out, pan(surge(rng, 0.45, 0.04, 300, 2000), -0.15), 0.95, 0.55)
    for at in 0.97 + rng.exponential(0.08, 7):
        put(out, pan(drop(rng, 260, 700, rng.uniform(0.05, 0.11)), -0.15), at, 0.32 * rng.uniform(0.4, 1))
    pull = band(noise(1.1, rng), 350, 2400) * curve(1.1, (0, 0), (0.4, 1), (0.65, 0.5), (1.1, 0))
    put(out, pan(ends(pull, 0.05, 0.3), -0.35), 1.32, 0.34)
    for at in 2.1 + np.sort(rng.uniform(0, 0.5, 7)):
        put(out, pan(drop(rng, 800, 1900, rng.uniform(0.03, 0.06)), -0.4), at, 0.13 * rng.uniform(0.4, 1))
    return room(out, rng, 0.5, 0.08) * curve(2.8, (0, 1), (2.5, 1), (2.8, 0))


@sound("effect")
def sit(rng):
    """Somebody sits down: clothes rub, the seat takes the weight, and the wood answers."""
    out = empty(0.85)
    put(out, cloth(rng, 0.34), 0, 0.55)
    put(out, struck(1, 0.3, [(155, 0.9, 0.12), (340, 0.6, 0.09), (720, 0.3, 0.05)], 0.004), 0.22, 0.32)
    put(out, pan(creak(rng, 0.36, 26, 46), 0.1), 0.27, 0.16)
    return room(out, rng, 0.3, 0.08) * curve(0.85, (0, 1), (0.72, 1), (0.85, 0))


@sound("effect")
def stand(rng):
    """Somebody gets up: the seat is let go with a short creak that rises, then clothes fall straight."""
    out = empty(0.75)
    put(out, pan(creak(rng, 0.24, 40, 78), 0.1), 0, 0.15)
    put(out, cloth(rng, 0.42, 850, 4200), 0.10, 0.6)
    put(out, struck(1, 0.2, [(210, 0.7, 0.08), (460, 0.5, 0.06), (980, 0.25, 0.04)], 0.003), 0.21, 0.16)
    return room(out, rng, 0.3, 0.08) * curve(0.75, (0, 1), (0.62, 1), (0.75, 0))


@sound("effect")
def finished(rng):
    """All eaten up: the empty cup is put down, and two warm wooden notes nod: that was good."""
    out = empty(1.2)
    put(out, struck(1, 0.2, [(430, 0.8, 0.08), (1080, 0.5, 0.06), (2150, 0.2, 0.03)], 0.001), 0, 0.35)
    for at, note, size in ((0.16, 72, 0.8), (0.34, 77, 1.0)):
        put(out, pan(marimba(note, 0.8, 0.8), 0.1), at, 0.5 * size)
        put(out, pan(marimba(note - 12, 0.7, 0.9), -0.1), at + 0.01, 0.2 * size)
    return room(out, rng, 0.5, 0.14) * curve(1.2, (0, 1), (0.95, 1), (1.2, 0))


@sound("effect")
def bell(rng):
    """The tower bell is struck once and heard over the whole island: the clapper, five main tones in pairs that beat slowly, and the air between."""
    long = 4.0
    out = empty(long)
    parts = [(0.5, 0.45, 5.5), (1, 0.8, 4.2), (1.19, 0.6, 3.4), (1.5, 0.35, 2.4), (2, 1, 2.6), (2.52, 0.3, 1.5), (3.01, 0.35, 1.2), (4.1, 0.2, 0.8)]
    for side, apart, much in ((-0.2, 0, 1), (0.4, 0.7, 0.4)):
        put(out, pan(struck(1, long, [(330 * ratio + apart * (1 + 0.3 * k), size, fade) for k, (ratio, size, fade) in enumerate(parts)], 0.005), side), 0, 0.3 * much)
    put(out, ends(band(noise(0.05, rng), 500, 2600), 0.002, 0.045), 0, 0.3)
    return room(out, rng, 1.8, 0.3) * curve(long, (0, 1), (2.6, 1), (long, 0))
