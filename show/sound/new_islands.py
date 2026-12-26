"""Tunes of the islands that are still being built. Same beat, bars and length as the others, and the same call hidden in each."""
from islands import BEAT, CHORDS, each, pen_on, picked
from players import accordion, block, brush, chime, choir, clarinet, deep, hand_drum, shaker, tune, vibes, whistle
from sounds import empty, flute, sound
from synth import hz, marimba, room, struck

COUNT = "69:.5 72:1 74:.5 79:2|77:1 76:.5 72:2.5|65:.5 67:.5 69:.5 70:.5 72:2|67:.5 69:.5 70:.5 72:.5 74:1"
CLIMB = ("65:.5 69:.5 72:1 69:1 65:1|67:1 70:1 74:1.5|69:.5 72:.5 76:1 72:1 69:1|70:1 74:1 77:1.5|76:1 74:.5 72:2|74:1 77:1 81:1.5|"
         "79:1.5 77:.5 76:1.5|67:1 70:1 72:1")
NINETY = tune(f"{COUNT}|69:.5 72:1 74:.5 79:2|77:1 76:.5 72:2.5|70:.5 72:.5 74:.5 76:.5 77:2|76:1 74:1 72:1|{CLIMB}|"
              f"{COUNT}|72:1 69:1 65:1.5|69:1 74:1 77:1.5|74:1.5 72:.5 70:1.5|72:1 74:1 76:1|74:1.5 77:.5 82:2|81:1 77:1 72:2|70:1 74:1 79:2|76:1 79:.5 76:.5 72:2|69:.5 72:1 74:.5 79:2|77:1 76:.5 74:2.5|70:.5 74:1 77:.5 74:2|76:1 74:.5 72:2")
NINETY_CHORDS = "F Dm F Gm F Dm Bb C  F Gm Am Bb C Dm C7 C7  F Dm F Gm F Dm Bb C  Bb F Gm C F Dm Gm C".split()

SLY = "64:.5 67:1 69:.5 74:2|72:1 71:.5 67:2.5|-:.5 69:.5 72:.5 71:.5 69:2|68:1 71:1 76:2"
BOAST = "67:.5 67:.5 72:1 76:2|74:.5 72:.5 74:1 67:2|69:.5 69:.5 74:1 77:2|76:1 74:.5 71:2.5|79:1.5 77:.5 76:2|77:1 76:.5 72:2.5|71:.5 72:.5 74:.5 71:.5 68:2|-:2 71:1 64:1"
BOASTER = tune(f"{SLY}|64:.5 67:1 69:.5 74:2|76:1 74:.5 72:2|65:.5 69:1 72:.5 76:1 74:1|71:1 68:1 64:2|{BOAST}|"
               f"{SLY}|72:1 69:1 64:2|67:1 72:1 76:2|74:1 72:.5 69:2|71:1 74:1 76:1.5|81:1 79:.5 76:2.5|77:1 76:.5 72:2.5|74:1 72:.5 69:2.5|71:1 68:1 64:2|69:.5 72:.5 76:1 74:2|72:1 69:1 65:2|64:.5 68:.5 71:1 76:2|74:.5 71:.5 68:1 64:2")
BOASTER_CHORDS = "Am C F E Am C Dm E  C G Dm G C F E E  Am C F E Am C Dm E  Am F Dm E Am F E E".split()

STEAM = "71:1 74:2 76:1|81:4|79:2 76:2|71:3"
SPRING = tune(f"{STEAM}|72:1 76:2 72:1|67:3|72:1 71:1 69:2|71:3|{STEAM}|76:1 79:1 83:2|81:3|79:1 76:1 74:2|74:3|"
              f"72:2 76:2|74:3|72:1 71:1 67:2|69:3|72:2 76:2|79:3|78:1 76:1 74:2|74:3|{STEAM}|72:1 76:1 79:2|74:3|72:1 71:1 69:1|69:3")
SPRING_CHORDS = "G D C G Am Em Am G  G D C G C D C G  C G Am D C Em D D  G D C G C G Am D".split()

STALL = "71:.5 74:1 76:.5 81:2|79:1 78:.5 74:2.5|76:.5 74:.5 71:.5 69:.5 71:2|-:1 71:.5 74:.5 76:1 74:1|71:.5 74:1 76:.5 81:2|79:1 78:.5 74:2.5|72:.5 76:.5 79:1 76:1 74:1|71:3"
CROWD = "79:.5 81:.5 83:1 81:.5 79:.5 76:1|78:1 74:1 69:2|76:.5 78:.5 79:1 78:.5 76:.5 72:1|74:3|79:.5 81:.5 83:1 81:.5 79:.5 76:1|78:1 81:1 78:2|83:1 81:.5 79:.5 78:1 75:1|76:3"
# The first time round lies an octave lower, so that the second one lifts.
MARKET = tune("59:.5 62:1 64:.5 69:2|67:1 66:.5 62:2.5|64:.5 62:.5 59:.5 57:.5 59:2|-:1 59:.5 62:.5 64:1 62:1|59:.5 62:1 64:.5 69:2|67:1 66:.5 62:2.5|"
              f"60:.5 64:.5 67:1 64:1 62:1|62:1 66:1 71:1.5|{CROWD}|{STALL}|72:1.5 76:.5 79:2|78:1 76:.5 74:2.5|71:1.5 74:.5 79:2|76:1 74:.5 71:2.5|72:1.5 76:.5 79:2|81:1 78:1 74:2|75:1 78:1 83:2|81:.5 79:.5 78:.5 75:.5 71:2")
MARKET_CHORDS = "Em D Em G Em D C Bm  Em D C G Em D B Em  Em D Em G Em D C Bm  C D G Em C D B B".split()


def under(low):
    """The bass note and the one it swings to."""
    return low if low > 37 else low + 12, low + 7 if low < 42 else low - 5


@sound("loop")
def ninety_nine(rng):
    """Card island where the number climbs. One more player joins every eight bars; in the second part the tune
    climbs higher and higher until it cannot go on, and falls back. Funny, not sad."""
    out = empty(128 * BEAT)
    pen = pen_on(out, rng)
    for bar, beat, note, long, touch in each(NINETY, rng):
        pen(marimba(note, .8, .4), bar, beat, .3 * touch, -.2)
        if bar >= 8:
            pen(struck(hz(note + 12), .6, [(1, 1, .4), (3.93, .12, .1)], .002), bar, beat, .07 * touch, .1)
        if bar >= 16:
            pen(clarinet(note - 12, long * BEAT * .75), bar, beat, .065 * touch, .25)
    strings = picked(NINETY_CHORDS, .35, .55, rng)
    for bar, name in enumerate(NINETY_CHORDS):
        (one, two), chord = under(CHORDS[name][0]), CHORDS[name][1]
        for beat, note in ((0, one), (1.5, one), (2, two), (3.5, two)):
            pen(deep(note, .6 * BEAT), bar, beat, .19 if beat % 1 == 0 else .1)
        for beat in (.5, 1, 2.5, 3):
            for k, note in enumerate(chord):
                pen(strings[note][rng.integers(3)], bar, beat + k * .01, .075, .4)
        # Dice in a cup.
        for half in range(8):
            pen(shaker(rng), bar, half / 2, .022 * (1 if half % 2 else .55), -.45)
        if 8 <= bar < 16:
            pen(block(520 * 2 ** ((bar - 8) / 12)), bar, 0, .06, -.5)
            pen(block(520 * 2 ** ((bar - 8) / 12)), bar, 2, .06, -.5)
    return room(out, rng, .9, .15, wrap=True)


@sound("loop")
def boaster(rng):
    """Bluffing island: tiptoes with a straight face. A sly clarinet over a creeping bass; in the second part it
    puffs itself up like a fanfare, is found out, and creeps on as if nothing had happened."""
    out = empty(128 * BEAT)
    pen = pen_on(out, rng)
    for bar, beat, note, long, touch in each(BOASTER, rng):
        proud = 8 <= bar < 15
        if proud:
            pen(accordion(note, long * BEAT * .85), bar, beat, .075 * touch, -.2)
            pen(accordion(note - 5, long * BEAT * .85), bar, beat, .03 * touch, .1)
        else:
            pen(clarinet(note, long * BEAT * (.6 if long <= 1 else .85)), bar, beat, .095 * touch, .1)
        if bar >= 24 or bar == 15:
            pen(vibes(note + 12, .8), bar, beat, .06 * touch, -.3)
    strings = picked(BOASTER_CHORDS, .3, .5, rng)
    for bar, name in enumerate(BOASTER_CHORDS):
        (one, two), (a, b, c) = under(CHORDS[name][0]), CHORDS[name][1]
        for beat, note in ((0, one), (1, two), (2, one + 12 if one < 41 else one), (3, two)):
            pen(deep(note, .55 * BEAT), bar, beat, .18)
        # Softer in the first bar: loud plucks there cost the MP3 so much that its first and last second differ, which is heard at the seam.
        for beat, note in ((.5, a), (1.5, c), (2.5, b), (3.5, c)):
            pen(strings[note][rng.integers(3)], bar, beat, .13 if bar else .06, .4)
        for beat in (1, 3):
            pen(brush(rng), bar, beat, .03, -.4)
        pen(block(840), bar, 3.5, .035, -.5)
        if bar == 15:
            # Found out: the fanfare leaves one soft chord behind.
            for note in (a, b, c):
                pen(vibes(note + 12, 1.6), bar, 0, .05, -.3)
    return room(out, rng, 1, .16, wrap=True)


@sound("loop")
def hot_spring(rng):
    """Hot spring island: shoulders under water. The call at half its speed on a flute, plucked strings that drip
    from high to low, now and then a drop, and soft voices for the steam. No drums."""
    out = empty(128 * BEAT)
    pen = pen_on(out, rng)
    for bar, beat, note, long, touch in each(SPRING, rng):
        pen(flute(note - (12 if 16 <= bar < 24 else 0), long * BEAT * .97), bar, beat, (.09 if 16 <= bar < 24 else .075) * touch, .12)
        if bar < 8 or bar >= 16:
            pen(vibes(note, 2.8), bar, beat, .1 * touch, -.25)
    strings = picked(SPRING_CHORDS, 2.2, .5, rng)
    for bar, name in enumerate(SPRING_CHORDS):
        low, (a, b, c) = CHORDS[name]
        pen(deep(under(low)[0], 3.2 * BEAT), bar, 0, .13)
        for beat, note, size in ((1, c, .8), (1.5, b, .65), (2, a, .7), (3, b, .45)):
            pen(strings[note][rng.integers(3)], bar, beat, .14 * size * rng.uniform(.85, 1), .35)
        pen(choir((a, b, c), 4 * BEAT + 1, .95), bar, 0, .02)
        if bar % 4 == 3:
            pen(chime(c + 24, 1.2), bar, 2.5, .03, -.6)
            pen(chime(b + 24, 1.2), bar, 3.5, .022, .6)
    return room(out, rng, 2.4, .26, wrap=True)


@sound("loop")
def night_market(rng):
    """Night market island: lanterns, steam and one stall too many. Bright plucked strings and an accordion trade the
    tune over hand drums that never quite stand still."""
    out = empty(128 * BEAT)
    pen = pen_on(out, rng)
    lead = {}
    for bar, beat, note, long, touch in each(MARKET, rng):
        if note not in lead:
            lead[note] = struck(hz(note), 1, [(1, 1, .7), (2, .45, .45), (3, .25, .3), (4, .12, .2), (5, .07, .12)], .001)
        crowd = 8 <= bar < 16
        if not crowd or bar >= 12:
            pen(lead[note], bar, beat, .17 * touch, -.2)
            if long >= 1.5:
                pen(lead[note], bar, beat + 1, .07 * touch, -.2)
        if crowd or bar >= 24:
            pen(accordion(note, long * BEAT * .85), bar, beat, (.075 if crowd else .045) * touch, .2)
        if 16 <= bar < 24:
            pen(whistle(note, long * BEAT * .9, rng), bar, beat, .035 * touch, .3)
    strings = picked(MARKET_CHORDS, .5, .5, rng)
    for bar, name in enumerate(MARKET_CHORDS):
        (one, two), chord = under(CHORDS[name][0]), CHORDS[name][1]
        for beat, note in ((0, one), (1.5, one), (2.5, two)):
            pen(deep(note, 1 * BEAT), bar, beat, .18 if beat == 0 else .13)
        for beat in (1, 2, 3.5):
            for k, note in enumerate(chord):
                pen(strings[note][rng.integers(3)], bar, beat + k * .012, .045 if bar < 8 else .07, .4)
        for beat, freq, size in ((0, 190, .8), (.5, 330, .4), (1.5, 330, .7), (2, 190, .6), (3, 330, .8), (3.5, 330, .45)):
            pen(hand_drum(freq), bar, beat, .075 * size * rng.uniform(.8, 1), -.35)
        for half in range(8):
            pen(shaker(rng), bar, half / 2, .014 * (1 if half % 2 else .5), .5)
    return room(out, rng, 1.1, .17, wrap=True)
