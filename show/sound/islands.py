"""Tunes of the islands after the first. Same beat, bars and length as `harbour` in tunes.py, and the same call hidden in each."""
from players import accordion, block, brush, chime, choir, clarinet, deep, kalimba, tune, vibes, whistle
from sounds import empty, sound
from synth import hz, pan, pluck, put, room, struck

BEAT = 60 / 96
SWING = 0.07


def pen_on(out, rng):
    def pen(x, bar, beat, gain, where=0.0):
        late = SWING if beat % 1 == 0.5 else 0
        put(out, pan(x, where) if x.ndim == 1 else x, (bar * 4 + beat + late) * BEAT + rng.uniform(0, 0.007), gain, wrap=True)
    return pen


def picked(names, seconds, bright, rng):
    """Three takes of every string a tune needs, and of no other: a new island must not change the older tunes."""
    return {note: [pluck(note, seconds, rng, bright) for _ in range(3)] for note in sorted({note for name in names for note in CHORDS[name][1]})}


def each(notes, rng):
    for bar, line in enumerate(notes):
        for beat, note, long in line:
            yield bar, beat, note, long, rng.uniform(.86, 1) * (1 if beat % 1 == 0 else .9)


CHORDS = {
    "Bm": (35, (62, 66, 71)), "G": (43, (62, 67, 71)), "Em": (40, (64, 67, 71)), "F#": (42, (61, 66, 70)), "A": (45, (61, 64, 69)), "D": (38, (62, 66, 69)),
    "F#m": (42, (61, 66, 69)), "C#m": (37, (64, 68, 73)), "E": (40, (59, 64, 68)), "F": (41, (60, 65, 69)), "Fm": (41, (60, 65, 68)), "Dm": (38, (62, 65, 69)),
    "Bb": (46, (62, 65, 70)), "Gm": (43, (62, 67, 70)), "C7": (36, (64, 67, 70)),
    "D7": (38, (60, 66, 69)), "C": (36, (64, 67, 72)), "Am": (45, (60, 64, 69)), "B": (47, (63, 66, 71)), "Cm": (36, (63, 67, 72)),
}
THINK = "66:.5 69:1 71:.5 76:2|74:1 73:.5 69:2.5|-:1 71:1 74:1 73:1|70:3|"
CASTLE = tune(THINK + "59:.5 62:.5 66:1 64:2|62:1 61:1 57:2|59:.5 62:.5 67:1 66:2|66:3|67:1 71:1 76:2|73:1 76:1 69:2|74:1.5 73:.5 69:2|71:3|67:.5 71:.5 74:1 71:2|70:1 73:1 76:2|74:1 73:.5 71:2.5|-:4|" + THINK +
              "71:.5 66:.5 62:1 64:2|62:1 61:1 57:2|62:.5 67:.5 71:1 69:2|66:3|66:.5 69:1 71:.5 76:2|74:1 73:.5 69:2.5|67:1 71:1 74:2|69:3|71:.5 67:1 64:.5 71:2|73:1 71:.5 69:2.5|74:1.5 73:.5 71:2|70:2.5")
CASTLE_CHORDS = "Bm G Em F# Bm A G F#  Em A D G Em F# Bm Bm  Bm G Em F# Bm A G F#  D A G D Em A Bm F#".split()
JOKE = "71:.5 74:1 76:.5 81:2|79:1 78:.5 74:2.5|76:.5 79:.5 76:1 71:2|72:1 76:1 79:1.5|"
TENT = tune(JOKE + "71:.5 74:1 76:.5 81:2|79:.5 76:.5 72:1 76:2|74:.5 76:.5 74:.5 72:.5 69:1 66:1|67:2|76:1.5 78:.5 79:2|78:1 75:1 71:2|79:1.5 78:.5 76:2|72:1 76:1 69:2|71:1 76:1 79:2|69:1 72:1 76:2|78:1 76:.5 75:.5 71:2|-:1 74:1 72:1 69:1|" + JOKE +
            "71:.5 74:1 71:.5 67:2|69:1 72:1 76:2|74:1 72:.5 69:2|71:2|79:1 76:.5 72:2.5|74:.5 71:1 74:.5 79:2|78:1 76:.5 74:2.5|71:3|76:.5 79:1 76:.5 72:2|75:1 72:.5 67:2.5|71:.5 74:1 76:.5 79:2|78:1 74:1 72:1 69:1")
TENT_CHORDS = "G D7 Em C G Am D7 G  Em B Em Am Em Am B D7  G D7 Em C G Am D7 G  C G D7 G C Cm G D7".split()

# At half the speed, for a place without hurry.
REST = "61:1 64:2 66:1|71:4|69:2 68:1 64:1|64:4"
BEACON = tune(REST + "|66:1 69:2 66:1|64:4|66:1.5 64:.5 62:2|64:3|" + REST + "|66:1 69:1 74:2|73:3|71:1.5 69:.5 66:2|68:3"
              "|74:3|73:1 71:1 68:2|71:3|69:1 64:3|66:1 69:1 73:2|71:3|69:3|-:2 64:1 62:1|" + REST + "|66:1 71:1 69:2|68:3|64:1 61:3|-:2 64:1 68:1")
BEACON_CHORDS = "A E F#m C#m D A Bm E  A E F#m C#m D A Bm E  D C#m Bm A D E A E  A E F#m C#m Bm E A E".split()
COCOA = "64:.5 67:1 69:.5 74:2|72:1 71:.5 67:2.5|"
SNOWMAN = tune(COCOA + "69:1 72:1 69:1 67:1|67:3|65:.5 69:1 72:.5 69:2|67:1 71:1 67:2|69:.5 67:.5 65:1 69:2|67:3|" +
               COCOA + "69:1 72:1 76:2|72:1.5 70:.5 68:2|67:1 72:1 76:2|76:1 74:1 72:2|74:.5 72:.5 69:1 65:2|67:1 69:1 71:2|"
               "69:.5 72:.5 76:1 74:1 72:1|71:1 68:1 64:2|69:.5 72:.5 76:1 72:2|79:1 74:1 71:2|69:.5 72:.5 77:1 76:1 74:1|76:1 72:1 67:2|62:1 65:1 69:2|71:1 69:1 67:2|" +
               COCOA + "69:1 72:1 69:1 67:1|67:3|69:1 72:1 77:2|76:1.5 74:.5 72:2|74:1 72:.5 69:2.5|71:1 69:1 67:1")
SNOWMAN_CHORDS = "C Em F C Dm Em F G  C Em F Fm C Am Dm G  Am E Am G F C Dm G  C Em F C F C Dm G".split()


@sound("loop")
def castle(rng):
    """Reversi island: thinking under a purple castle. A bright voice asks, a dark one answers, a clock ticks.
    The last eight bars turn the same call from minor to major, like discs that flip at the end."""
    out = empty(128 * BEAT)
    pen = pen_on(out, rng)
    for bar, beat, note, long, touch in each(CASTLE, rng):
        dark = bar % 16 in (4, 5, 6, 7) and bar < 24
        if dark:
            pen(clarinet(note, long * BEAT * .92), bar, beat, .13 * touch, .3)
            pen(vibes(note + 12, 1.2), bar, beat, .05 * touch, .3)
        else:
            pen(vibes(note, 2.2), bar, beat, .27 * touch, -.25)
            pen(struck(hz(note + 12), 1, [(1, 1, .7), (2.76, .2, .25)], .002), bar, beat, (.09 if bar >= 24 else .04) * touch, -.25)
            if 8 <= bar < 16 or bar >= 24:
                pen(clarinet(note - 12, long * BEAT * .9), bar, beat, .05 * touch, .3)
    strings = picked(CASTLE_CHORDS, .5, .5, rng)
    for bar, name in enumerate(CASTLE_CHORDS):
        low, (a, b, c) = CHORDS[name]
        pen(deep(low if low > 37 else low + 12, 1.8 * BEAT), bar, 0, .17)
        pen(deep(low + 7 if low < 42 else low - 5, 1.3 * BEAT), bar, 2.5, .11)
        for beat, note, size in ((.5, a, .7), (1, b, .9), (1.5, c, .6), (2, b, .5), (3, a, .8), (3.5, c, .6)):
            pen(strings[note][rng.integers(3)], bar, beat, .15 * size, .4)
        for beat in range(4):
            pen(block(980 if beat % 2 == 0 else 740), bar, beat, .035 * (1 if beat % 2 == 0 else .8), -.5)
        pen(choir((a, b, c), 4 * BEAT + .8, .75), bar, 0, .012)
    return room(out, rng, 1.6, .2, wrap=True)


@sound("loop")
def tent(rng):
    """Hearts island: a small tent band that takes losing with a smile. Accordion and clarinet over a hopping bass;
    in the second part everybody is sad for eight bars, and gets over it."""
    out = empty(128 * BEAT)
    pen = pen_on(out, rng)
    for bar, beat, note, long, touch in each(TENT, rng):
        sad = 8 <= bar < 16
        short = long * BEAT * (.95 if sad or long >= 2 else .7)
        if not sad:
            pen(accordion(note, short, 1.6), bar, beat, .09 * touch, -.25)
        if sad or bar >= 16:
            pen(clarinet(note - (0 if sad else 12), short), bar, beat, (.072 if sad else .07) * touch, .2)
        if bar >= 24 or bar < 8:
            pen(struck(hz(note + 12), .5, [(1, 1, .3), (3.93, .15, .08)], .002), bar, beat, .05 * touch, .1)
    strings = picked(TENT_CHORDS, .32, .5, rng)
    for bar, name in enumerate(TENT_CHORDS):
        low, chord = CHORDS[name]
        sad = 8 <= bar < 16
        fifth = low + 7 if low < 42 else low - 5
        for beat, note in ((0, low if low > 37 else low + 12), (2, fifth)):
            pen(deep(note, (1.6 if sad else .7) * BEAT), bar, beat, .2)
        for beat in (1, 3):
            for k, note in enumerate(chord):
                pen(strings[note][rng.integers(3)], bar, beat + k * .012, .1, .4)
                if not sad:
                    pen(accordion(note, .3 * BEAT), bar, beat, .016, -.35)
            pen(brush(rng), bar, beat, .03 * rng.uniform(.8, 1), -.4)
            if not sad:
                pen(brush(rng), bar, beat + .5, .014, -.4)
        # Soft voices hold it together, and swell where everybody is sad.
        pen(choir(chord, 4 * BEAT + .8, .75), bar, 0, .016 if sad else .011 if bar in (7, 16) else .008)
    # Two hops on the wooden box after the joke has landed.
    for bar in (7, 23):
        for beat, freq in ((2.5, 660), (3, 880)):
            pen(block(freq), bar, beat, .07, .4)
    return room(out, rng, .9, .15, wrap=True)


@sound("loop")
def beacon(rng):
    """Lighthouse island, where nobody has to do anything. The call at half its speed, whistled from a hammock
    over a slow guitar; no drums, long gaps, and a light that comes round every two bars."""
    out = empty(128 * BEAT)
    pen = pen_on(out, rng)
    for bar, beat, note, long, touch in each(BEACON, rng):
        if 8 <= bar < 24:
            pen(whistle(note, long * BEAT * .96, rng), bar, beat, .062 * touch, .15)
        if bar < 16 or bar >= 24:
            pen(vibes(note, 3), bar, beat, (.12 if bar >= 8 else .23) * touch, -.2)
            if bar < 8:
                pen(vibes(note + 12, 2), bar, beat, .06 * touch, -.2)
        if bar >= 24:
            pen(whistle(note + 12, long * BEAT * .96, rng), bar, beat, .035 * touch, .2)
    strings = picked(BEACON_CHORDS, 2.4, .3, rng)
    for bar, name in enumerate(BEACON_CHORDS):
        low, (a, b, c) = CHORDS[name]
        pen(deep(low if low > 37 else low + 12, 3.4 * BEAT), bar, 0, .14)
        for beat, note, size in ((.5, a, .7), (1, b, .75), (2, c, .8), (3, b, .55)):
            pen(strings[note][rng.integers(3)], bar, beat, (.12 if bar < 8 else .15) * size * rng.uniform(.85, 1), .35)
        pen(choir((a, b, c), 4 * BEAT + 1, .95), bar, 0, .017 if bar < 8 else .022)
        if bar % 2 == 0:
            for k, note in enumerate((c + 12, b + 12)):
                pen(chime(note, 2), bar, 3 + k * .5, .028, .6 - k * 1.2)
    return room(out, rng, 2.4, .27, wrap=True)


@sound("loop")
def snowman(rng):
    """Snow island: hot cocoa by the stove. Warm music box and strings; in the third part the snowman waddles by
    on a clarinet. Few bells, because the sound of the island has them already."""
    out = empty(128 * BEAT)
    pen = pen_on(out, rng)
    for bar, beat, note, long, touch in each(SNOWMAN, rng):
        if 16 <= bar < 24:
            pen(clarinet(note, long * BEAT * .75), bar, beat, .15 * touch, .2)
            pen(kalimba(note + 12, .9), bar, beat, .1 * touch, -.2)
        else:
            pen(kalimba(note, 1.7), bar, beat, .22 * touch, -.2)
            pen(kalimba(note + 12, 1.3), bar, beat, .09 * touch, -.1)
            if bar >= 8:
                pen(clarinet(note - 12, long * BEAT * .9), bar, beat, .055 * touch, .25)
    strings = picked(SNOWMAN_CHORDS, .7, .35, rng)
    for bar, name in enumerate(SNOWMAN_CHORDS):
        low, (a, b, c) = CHORDS[name]
        waddle = 16 <= bar < 24
        for beat, note in ((0, low if low > 37 else low + 12), (2, low + 7 if low < 42 else low - 5)):
            pen(deep(note, (.8 if waddle else 1.6) * BEAT), bar, beat, .17)
        for beat, note, size in (((1, a, .9), (1, b, .9), (3, a, .8), (3, c, .8)) if waddle else ((.5, a, .7), (1, b, .8), (1.5, c, .7), (2.5, b, .7), (3, c, .8), (3.5, a, .5))):
            pen(strings[note][rng.integers(3)], bar, beat, .14 * size, .38)
        pen(choir((a, b, c), 4 * BEAT + .8, .75), bar, 0, .018)
        for beat in (1, 3):
            pen(brush(rng), bar, beat, .017 * rng.uniform(.8, 1), -.4)
    return room(out, rng, 1.3, .2, wrap=True)
