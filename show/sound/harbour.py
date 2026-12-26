"""The tune of the entrance island: by day, at dusk and at night."""
from players import bass, brush, chime, choir, clarinet, deep, hand_drum, kalimba, pad, shaker, vibes, whistle
from sounds import empty, sound
from synth import hz, pan, pluck, put, room, struck

BEAT = 60 / 96
BAR = 4 * BEAT
BARS = 32
# The second of two quavers comes a little late: a stroll, not a march.
SWING = 0.07


def at(bar, beat):
    late = SWING if beat % 1 == 0.5 else 0
    return (bar * 4 + beat + late) * BEAT


# Root for the bass, then the four notes the guitar picks.
CHORDS = {
    "D": (38, (57, 61, 64, 66)), "Bm": (35, (57, 59, 62, 66)), "G": (43, (55, 59, 62, 66)), "A": (45, (55, 59, 61, 64)),
    "F#m": (42, (57, 61, 64, 66)), "Em": (40, (55, 59, 62, 64)), "A/G": (43, (57, 61, 64, 69)), "Gm": (43, (55, 58, 62, 64)),
}
HARBOUR = "D Bm G A D F#m Em A  D Bm G A D F#m Em A  G A/G F#m Bm Em Gm D A  D Bm G Gm F#m Bm Em A".split()
CALL = [[(0, 66, .5), (.5, 69, 1), (1.5, 71, .5), (2, 76, 1.75)], [(0, 74, 1), (1, 73, .5), (1.5, 69, 2)]]
STROLL = CALL + [
    [(.5, 71, .5), (1, 74, 1), (2, 71, .5), (2.5, 69, 1.25)], [(0, 67, .5), (.5, 69, 1), (1.5, 64, 2)],
    CALL[0], [(0, 73, 1), (1, 76, .5), (1.5, 73, .5), (2, 69, 1.5)],
    [(0, 71, .5), (.5, 74, 1), (1.5, 71, .5), (2, 67, 1), (3, 71, .75)], [(0, 69, 2.5)],
]
STROLL_ON = STROLL[:4] + [[(0, 66, 1), (1, 69, 1), (2, 74, 1.75)], STROLL[5]] + [[(0, 67, .5), (.5, 71, 1), (1.5, 74, .5), (2, 73, 1), (3, 71, .75)], [(0, 73, 1), (1, 71, .5), (1.5, 69, 2)]]
SEA_VIEW = [
    [(0, 74, 1.9), (2, 78, 1.6)], [(0, 76, 2.5), (3, 73, .8)], [(0, 73, 1), (1, 76, .5), (1.5, 73, 2)], [(0, 74, 2.6)],
    [(0, 71, 1), (1, 74, .5), (1.5, 79, 2)], [(0, 76, 1.5), (1.5, 74, .5), (2, 70, 1.6)], [(0, 69, 1.9), (2, 66, 1.2)], [(0, 64, .5), (.5, 69, 2.5)],
]
BACK = CALL + [
    STROLL[2], [(0, 70, .5), (.5, 74, 1), (1.5, 76, 2)], [(0, 73, 1), (1, 69, 1), (2, 76, 1.5)], [(0, 74, 1.5), (1.5, 73, .5), (2, 71, 1.5)],
    [(0, 71, .5), (.5, 67, 1), (1.5, 71, .5), (2, 74, 1.5)], [(0, 73, 1), (1, 71, .5), (1.5, 69, 1.5)],
]
# Small answers in the gaps of the tune: (bar, beat, note).
SPARKS = [(7, 2.5, 81), (7, 3, 85), (7, 3.5, 88), (15, 3, 85), (15, 3.5, 83), (19, 3, 86), (19, 3.5, 90), (23, 2.5, 88), (23, 3, 85), (23, 3.5, 81), (31, 3, 83), (31, 3.5, 85)]


@sound("loop")
def harbour(rng):
    """Entrance island by day: a morning walk from the pier to the square. Kalimba and a
    whistler share the tune over picked strings, soft bass, hand drums and a shaker."""
    out = empty(BARS * BAR)
    add = lambda x, bar, beat, gain, where=0.0: put(out, pan(x, where) if x.ndim == 1 else x, at(bar, beat) + rng.uniform(0, 0.008), gain, wrap=True)
    for first, tune, wood, air in ((0, STROLL, .34, 0), (8, STROLL_ON, .32, .055), (16, SEA_VIEW, 0, .115), (24, BACK, .34, .06)):
        for number, notes in enumerate(tune):
            for beat, note, long in notes:
                touch = rng.uniform(0.85, 1.0) * (1 if beat % 1 == 0 else 0.9)
                if wood:
                    add(kalimba(note, 1.6), first + number, beat, wood * touch, -0.2)
                if air:
                    add(whistle(note + 12 if first != 16 else note, long * BEAT, rng), first + number, beat, air * touch, 0.22)
    strings = {note: [pluck(note, 1.3, rng, 0.4) for _ in range(3)] for note in sorted({note for _, chord in CHORDS.values() for note in chord})}
    for bar, name in enumerate(HARBOUR):
        low, chord = CHORDS[name]
        for beat, note, size in ((0, low, 1), (1.5, low + 12, .5), (2.5, low + 7 if name != "A/G" else low, .7)):
            add(bass(note, 1.3 * BEAT), bar, beat, 0.2 * size)
        for beat, note, size in ((0, 0, .8), (.5, 2, .6), (1, 3, .75), (1.5, 1, .55), (2, 2, .7), (2.5, 3, .7), (3, 1, .6), (3.5, 2, .5)):
            if rng.random() > 0.1:
                add(strings[chord[note]][rng.integers(3)], bar, beat, 0.13 * size * rng.uniform(.85, 1), 0.38)
        add(pad(chord[1:], BAR + 0.7), bar, 0, 0.018 if 16 <= bar < 24 else 0.011)
        for half in range(8):
            add(shaker(rng), bar, half / 2, 0.02 * (1 if half % 2 else 0.5) * rng.uniform(.75, 1), -0.45)
        for beat, freq, size in ((1, 300, .6), (2.5, 215, .8), (3, 300, .7), (3.5, 300, .35)):
            if not 16 <= bar < 20:
                add(hand_drum(freq), bar, beat, 0.07 * size * rng.uniform(.8, 1), -0.3)
    for bar, beat, note in SPARKS:
        add(struck(hz(note), 1.2, [(1, 1, 1.1), (2.76, .25, .4)], 0.002), bar, beat, 0.05, 0.45)
    return room(out, rng, 1.2, 0.17, wrap=True)


def later(rng):
    """What the evening and the night share with the day: the same bars, so the sky can change in the middle of a tune."""
    out = empty(BARS * BAR)
    add = lambda x, bar, beat, gain, where=0.0: put(out, pan(x, where) if x.ndim == 1 else x, at(bar, beat) + rng.uniform(0, 0.01), gain, wrap=True)
    notes = [(first + number, beat, note, long) for first, tune in ((0, STROLL), (8, STROLL_ON), (16, SEA_VIEW), (24, BACK)) for number, line in enumerate(tune) for beat, note, long in line]
    return out, add, notes


def picked(seconds, bright, rng):
    return {note: [pluck(note, seconds, rng, bright) for _ in range(3)] for note in sorted({note for name in set(HARBOUR) for note in CHORDS[name][1]})}


@sound("loop")
def harbour_dusk(rng):
    """Entrance island at dusk: the lamps go on one by one. Vibraphone and a low clarinet have the tune,
    the drums have gone home and a brush keeps the step."""
    out, add, notes = later(rng)
    for bar, beat, note, long in notes:
        touch = rng.uniform(.87, 1) * (1 if beat % 1 == 0 else .9)
        view = 16 <= bar < 24
        if not view:
            add(vibes(note, 2.4), bar, beat, .27 * touch, -.2)
        if view or bar >= 8:
            add(clarinet(note - (0 if view else 12), long * BEAT * .95), bar, beat, (.1 if view else .055) * touch, .2)
        if view:
            add(vibes(note, 2.4), bar, beat, .08 * touch, -.2)
    strings = picked(1.8, .32, rng)
    for bar, name in enumerate(HARBOUR):
        low, chord = CHORDS[name]
        add(bass(low, 2 * BEAT), bar, 0, .19)
        add(bass(low + 7 if name != "A/G" else low, 1.3 * BEAT), bar, 2.5, .11)
        for beat, note, size in ((.5, 2, .6), (1, 3, .75), (2, 2, .65), (2.5, 1, .6), (3.5, 3, .5)):
            add(strings[chord[note]][rng.integers(3)], bar, beat, .13 * size * rng.uniform(.85, 1), .38)
        add(pad(chord[1:], BAR + .7), bar, 0, .017)
        for beat in (1, 3):
            add(brush(rng), bar, beat, .024 * rng.uniform(.8, 1), -.4)
    for bar, beat, note in SPARKS:
        add(chime(note, 1.6), bar, beat, .05, .45)
    return room(out, rng, 1.7, .21, wrap=True)


@sound("loop")
def harbour_night(rng):
    """Entrance island at night: lanterns on black water. A music box plays the tune, only its main notes in the
    first and last part; somebody hums along where the sea comes into view. No drums."""
    out, add, notes = later(rng)
    for bar, beat, note, long in notes:
        touch = rng.uniform(.88, 1)
        view = 16 <= bar < 24
        if long < 1 and not view:
            continue
        add(chime(note + 12, 2.4), bar, beat, (.07 if view else .15) * touch, -.15)
        add(kalimba(note, 2.2), bar, beat, (.09 if view else .17) * touch, -.15)
        if view:
            add(whistle(note, long * BEAT * .97, rng), bar, beat, .05 * touch, .2)
    strings = picked(2.4, .24, rng)
    for bar, name in enumerate(HARBOUR):
        low, chord = CHORDS[name]
        add(deep(low if low > 37 else low + 12, 3.2 * BEAT), bar, 0, .13)
        for beat, note, size in ((0, 0, .7), (1, 2, .65), (2, 3, .7), (3, 1, .5)):
            add(strings[chord[note]][rng.integers(3)], bar, beat, .13 * size * rng.uniform(.85, 1), .35)
        add(choir(chord[1:], BAR + .9, .85), bar, 0, .017)
    for bar, beat, note in SPARKS:
        add(chime(note, 2.2), bar, beat, .035, .5)
    return room(out, rng, 2.4, .27, wrap=True)
