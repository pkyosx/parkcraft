"""Two rounds of real Christmas songs, in their own rhythm and at the speed people sing them, arranged and played by this program.
Where each melody comes from, and why it may be used, is in TUNES.md."""
from players import chime, choir, deep, sleigh, tune
from sounds import empty, flute, sound
from synth import hz, pan, pluck, put, room, struck

CHORDS = {
    "D": (38, (62, 66, 69)), "G": (43, (62, 67, 71)), "A": (45, (61, 64, 69)), "A7": (45, (61, 64, 67)), "Bm": (47, (62, 66, 71)),
    "E7": (40, (62, 64, 68)), "C": (48, (64, 67, 72)), "Am": (45, (60, 64, 69)), "D7": (50, (60, 66, 69)),
}
VERSE = tune("57:1 66:1 64:1 62:1|57:3 57:.5 57:.5|57:1 66:1 64:1 62:1|59:4|59:1 67:1 66:1 64:1|61:4|69:1 69:1 67:1 64:1|66:4|"
             "57:1 66:1 64:1 62:1|57:4|57:1 66:1 64:1 62:1|59:3 59:1|59:1 67:1 66:1 64:1|69:1 69:1 69:1 69:1|71:1 69:1 67:1 64:1|62:2 69:2")
VERSE_CHORDS = "D D D G G A A7 D D D D G G A A7 D".split()
JINGLE = tune("66:1 66:1 66:2|66:1 66:1 66:2|66:1 69:1 62:1.5 64:.5|66:4|67:1 67:1 67:1.5 67:.5|67:1 66:1 66:1 66:.5 66:.5|66:1 64:1 64:1 66:1|64:2 69:2|"
              "66:1 66:1 66:2|66:1 66:1 66:2|66:1 69:1 62:1.5 64:.5|66:4|67:1 67:1 67:1.5 67:.5|67:1 66:1 66:1 66:.5 66:.5|69:1 69:1 67:1 64:1|62:3.5")
JINGLE_CHORDS = "D D D D G D E7 A D D D D G D A7 D".split()
JOY = tune("74:1 73:.75 71:.25 69:1.5 67:.5|66:1 64:1 62:1.5 69:.5|71:1.5 71:.5 73:1.5 73:.5|74:1.5 74:.5 74:.5 73:.5 71:.5 69:.5|"
           "69:.75 67:.25 66:.5 74:.5 74:.5 73:.5 71:.5 69:.5|69:.75 67:.25 66:.5 66:.5 66:.5 66:.5 66:.5 66:.25 67:.25|"
           "69:1.5 67:.25 66:.25 64:.5 64:.5 64:.5 64:.25 66:.25|67:1.5 66:.25 64:.25 62:.5 74:1 71:.5|69:.75 67:.25 66:.5 67:.5 66:1 64:1|62:3")
# Several names in a bar share it equally.
JOY_CHORDS = "D D,A7,D,D G,A D D D D,A7 A7,D D,D,D,A7 D".split()
HALL = "69:1.5 67:.5 66:1 64:1|62:1 64:1 66:1 62:1|64:.5 66:.5 67:.5 64:.5 66:1.5 64:.5|62:1 61:1 62:2"
DECK = tune(f"{HALL}|{HALL}|64:1.5 66:.5 67:1 64:1|66:1.5 67:.5 69:1 64:1|66:.5 68:.5 69:1 71:.5 73:.5 74:1|73:1 71:1 69:2|"
            "69:1.5 67:.5 66:1 64:1|62:1 64:1 66:1 62:1|71:.5 71:.5 71:.5 71:.5 69:1.5 67:.5|66:1 64:1 62:2")
DECK_CHORDS = "D D A7,D A7,D D D A7,D A7,D A7 D,A D,Bm E7,A D D G,D A7,D".split()

SILENT = tune("69:1.5 71:.5 69:1|66:3|69:1.5 71:.5 69:1|66:3|76:2 76:1|73:3|74:2 74:1|69:3|71:2 71:1|74:1.5 73:.5 71:1|69:1.5 71:.5 69:1|66:3|"
              "71:2 71:1|74:1.5 73:.5 71:1|69:1.5 71:.5 69:1|66:3|76:2 76:1|79:1.5 76:.5 73:1|74:3|78:3|74:1 69:1 66:1|69:1.5 67:.5 64:1|62:3|-:2 74:1")
SILENT_CHORDS = "D D D D A7 A7 D D G G D D G G D D A7 A7 D D D A7 D G".split()
CRADLE = "74:1.5 72:.5 71:1|71:1 69:1 67:1|67:1.5 66:.5 64:1|62:2 62:1"
MANGER = tune(f"{CRADLE}|62:1.5 64:.5 62:1|62:1 69:1 66:1|64:1 62:1 67:1|71:2 74:1|{CRADLE}|72:1.5 71:.5 69:1|71:1 69:1 67:1|69:1 64:1 66:1|67:3")
MANGER_CHORDS = "G G C G G D7 C,G,G G G G C G D7 G Am,Am,D7 G".split()


def score(parts):
    """An empty track for songs of (melody, chords, beats in a minute, beats in a bar), and where each bar of it begins."""
    begin, bars = 0, []
    for number, (notes, chords, tempo, count) in enumerate(parts):
        for bar, line in enumerate(notes):
            bars.append((number, bar / len(notes), line, chords[bar].split(","), begin, 60 / tempo, count))
            begin += count * 60 / tempo
    return empty(begin), bars


def pen_on(out, rng):
    return lambda x, at, gain, where=0.0: put(out, pan(x, where) if x.ndim == 1 else x, at + rng.uniform(0, .005), gain, wrap=True)


def picked(parts, seconds, bright, rng, more=()):
    names = {name for _, chords, _, _ in parts for bar in chords for name in bar.split(",")}
    notes = {note + step for name in names for note in CHORDS[name][1] for step in (0, *more)}
    return {note: [pluck(note, seconds, rng, bright) for _ in range(3)] for note in sorted(notes)}


@sound("loop")
def christmas_day(rng):
    """Jingle Bells with its verse, Joy to the World, Deck the Halls: bells and marimba, hopping bass and strings, a sleigh."""
    parts = [(VERSE, VERSE_CHORDS, 200, 4), (JINGLE, JINGLE_CHORDS, 200, 4), (JOY, JOY_CHORDS, 120, 4), (DECK, DECK_CHORDS, 150, 4)]
    out, bars = score(parts)
    pen, strings = pen_on(out, rng), picked(parts, .6, .45, rng)
    ring = [(f, p) for f, p in zip(rng.uniform(4200, 8800, 14), rng.uniform(0, 6, 14))]
    for part, through, line, names, begin, beat, count in bars:
        for when, note, long in line:
            at, touch = begin + when * beat, rng.uniform(.88, 1) * (1 if when % 2 == 0 else .92)
            pen(chime(note + 12, 1), at, .2 * touch, -.12)
            pen(struck(hz(note), .8, [(1, 1, .8), (3.93, .2, .22), (9.2, .04, .08)], .003), at, .21 * touch, -.18)
            # The refrain, and the second half of the other songs, have a flute along.
            if part == 1 or part > 1 and through >= .5:
                pen(flute(note, long * beat * .85), at, .075 * touch, .2)
        for when in range(count):
            low, chord = CHORDS[names[when * len(names) // count]]
            at = begin + when * beat
            if when % 2 == 0:
                other = low if when == 0 or len(names) > 1 else low + 7 if low < 43 else low - 5
                pen(deep(other, 1.3 * beat), at, .19 if when == 0 else .15)
            else:
                for k, note in enumerate(chord):
                    pen(strings[note][rng.integers(3)], at + k * .012, .08, .35)
            pen(sleigh(rng, ring), at, .03 * (1 if when % 2 == 0 else .55) * rng.uniform(.85, 1), -.4)
            if part == 2:
                pen(sleigh(rng, ring), at + beat / 2, .011, -.4)
    return room(out, rng, 1, .15, wrap=True)


@sound("loop")
def christmas_night(rng):
    """All of Silent Night, then Away in a Manger, both in three: music box, harp, flute and soft voices."""
    parts = [(SILENT, SILENT_CHORDS, 90, 3), (MANGER, MANGER_CHORDS, 90, 3)]
    out, bars = score(parts)
    pen, strings = pen_on(out, rng), picked(parts, 2.2, .28, rng, (-12,))
    for part, through, line, names, begin, beat, count in bars:
        sung = through >= .5
        for when, note, long in line:
            at, touch = begin + when * beat, rng.uniform(.9, 1)
            pen(chime(note + 12, 2.2), at, (.11 if sung else .16) * touch, -.12)
            pen(struck(hz(note), 1.8, [(1, 1, 1.6), (2, .1, .8)], .006), at, .16 * touch, -.12)
            if sung:
                pen(flute(note, long * beat * .97), at, .08 * touch, .15)
        for third, name in enumerate(names):
            low, (a, b, c) = CHORDS[name]
            if third == 0 or name != names[third - 1]:
                pen(deep(low, 2.4 * beat / (1 if len(set(names)) == 1 else 2)), begin + third * beat, .12)
        for when, pick, size in ((0, 0, .8), (.5, 1, .55), (1, 2, .7), (1.5, 0, .5), (2, 1, .65), (2.5, 2, .45)):
            note = CHORDS[names[int(when * len(names) / count)]][1][pick] - (12 if when < 1.5 else 0)
            pen(strings[note][rng.integers(3)], begin + when * beat, .1 * size * rng.uniform(.88, 1), .35)
        if len(set(names)) == 1:
            pen(choir(CHORDS[names[0]][1], count * beat + .8, .75), begin, .016)
    return room(out, rng, 2, .23, wrap=True)
