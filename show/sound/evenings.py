"""Dusk and night of every island but the first, whose own are in harbour.py. The tune, the chords and the bars are those of the
day, so the sky can change in the middle of a tune; the players go home one by one. What each island keeps is what makes it that island:
the clock of the castle, the accordion of the tent, the whistle of the lighthouse, and so on."""
import islands
import new_islands
from islands import BEAT, CHORDS, each, pen_on, picked
from players import accordion, block, brush, chime, choir, clarinet, deep, hand_drum, kalimba, vibes, whistle
from sounds import SOUNDS, empty, flute
from synth import hz, marimba, room, struck

# How a melody is played: (note, seconds it is written for, rng) -> sound. The first group rings out by itself.
PLAYERS = {
    "vibes": lambda note, long, rng: vibes(note, 2.6), "kalimba": lambda note, long, rng: kalimba(note, 2.2), "chime": lambda note, long, rng: chime(note, 2.4),
    "marimba": lambda note, long, rng: marimba(note, 1.1, .8), "strings": lambda note, long, rng: struck(hz(note), 1.4, [(1, 1, 1), (2, .35, .6), (3, .15, .35)], .002),
    "clarinet": lambda note, long, rng: clarinet(note, long * .95), "flute": lambda note, long, rng: flute(note, long * .95),
    "whistle": lambda note, long, rng: whistle(note, long * .95, rng), "accordion": lambda note, long, rng: accordion(note, long * .9),
}
DUSK = [(.5, 0, .6), (1, 1, .75), (2, 2, .65), (2.5, 1, .5), (3.5, 2, .5)]
NIGHT = [(0, 0, .65), (1, 1, .6), (2, 2, .65), (3, 1, .45)]


def tick(every, high=900, low=680, size=.03):
    return lambda pen, rng, bar: [pen(block(high if beat % 4 == 0 else low), bar, beat, size, -.5) for beat in range(0, 4, every)]


def sweep(size):
    return lambda pen, rng, bar: [pen(brush(rng), bar, beat, size * rng.uniform(.8, 1), -.4) for beat in (1, 3)]


def skins(size):
    return lambda pen, rng, bar: [pen(hand_drum(freq), bar, beat, size * part * rng.uniform(.8, 1), -.35) for beat, freq, part in ((0, 190, .8), (1.5, 330, .6), (3, 330, .7))]


def lamp(pen, rng, bar):
    """The light of the lighthouse comes round."""
    if bar % 2 == 0:
        for k, note in enumerate(CHORDS[islands.BEACON_CHORDS[bar]][1][:0:-1]):
            pen(chime(note + 12, 2), bar, 3 + k * .5, .028, .6 - k * 1.2)


def drops(pen, rng, bar):
    if bar % 4 == 3:
        pen(chime(CHORDS[new_islands.SPRING_CHORDS[bar]][1][2] + 24, 1.2), bar, 2.5, .024, -.6)


# island: (melody, chords, {sky: (players of (name, octaves up, size), strings' seconds and brightness, step, voices, echo)}).
# Shorter notes than `keep` are left out where a night has room for only the main ones.
ISLANDS = {
    "castle": (islands.CASTLE, islands.CASTLE_CHORDS, {
        "dusk": ([("clarinet", 0, .085), ("vibes", 0, .1)], (1.2, .35), tick(2), .014, (1.8, .21), 0),
        "night": ([("vibes", 0, .2), ("chime", 1, .05)], (2, .25), tick(4, size=.022), .018, (2.4, .26), 1)}),
    "tent": (islands.TENT, islands.TENT_CHORDS, {
        "dusk": ([("accordion", 0, .06), ("clarinet", -1, .05)], (.8, .35), sweep(.022), .01, (1.3, .18), 0),
        "night": ([("clarinet", -1, .075), ("kalimba", 0, .13)], (1.6, .28), None, .016, (2, .23), 1)}),
    "beacon": (islands.BEACON, islands.BEACON_CHORDS, {
        "dusk": ([("whistle", 0, .07), ("kalimba", 1, .1)], (2.4, .28), lamp, .02, (2.4, .26), 0),
        "night": ([("chime", 1, .11), ("kalimba", 0, .13)], (2.4, .22), lamp, .024, (2.8, .3), 0)}),
    "snowman": (islands.SNOWMAN, islands.SNOWMAN_CHORDS, {
        "dusk": ([("kalimba", 0, .19), ("clarinet", 0, .035)], (1.4, .3), sweep(.013), .018, (1.8, .22), 0),
        "night": ([("kalimba", 0, .17), ("flute", 0, .03)], (2.2, .24), None, .022, (2.4, .26), 1)}),
    "ninety_nine": (new_islands.NINETY, new_islands.NINETY_CHORDS, {
        "dusk": ([("marimba", 0, .22), ("clarinet", -1, .05)], (.9, .4), sweep(.018), .01, (1.4, .19), 0),
        "night": ([("marimba", 0, .2), ("chime", 1, .05)], (1.8, .28), None, .016, (2, .24), 1)}),
    "boaster": (new_islands.BOASTER, new_islands.BOASTER_CHORDS, {
        "dusk": ([("clarinet", 0, .085), ("vibes", 0, .06)], (.8, .35), sweep(.02), .01, (1.5, .19), 0),
        "night": ([("vibes", 0, .19), ("clarinet", -1, .04)], (1.8, .25), tick(4, 760, 760, .018), .016, (2.2, .25), 1)}),
    "hot_spring": (new_islands.SPRING, new_islands.SPRING_CHORDS, {
        "dusk": ([("flute", 0, .07), ("kalimba", 0, .07)], (2.2, .4), drops, .02, (2.6, .27), 0),
        "night": ([("chime", 0, .15), ("flute", -1, .06)], (2.6, .28), drops, .024, (3, .3), 0)}),
    # This one wakes up when it gets dark, so its night is fuller than its day.
    "night_market": (new_islands.MARKET, new_islands.MARKET_CHORDS, {
        "dusk": ([("strings", 0, .14), ("whistle", 0, .035)], (.9, .4), skins(.05), .01, (1.3, .19), 0),
        "night": ([("strings", 0, .14), ("accordion", 0, .06), ("chime", 1, .03)], (.5, .5), lambda pen, rng, bar: (skins(.085)(pen, rng, bar), sweep(.03)(pen, rng, bar)), 0, (1.2, .18), 0)}),
}


def evening(melody, chords, sky, players, ring, step, voices, echo, keep):
    def play(rng):
        out = empty(128 * BEAT)
        pen = pen_on(out, rng)
        for bar, beat, note, long, touch in each(melody, rng):
            if long < keep:
                continue
            for number, (name, up, size) in enumerate(players):
                # The second player comes in after eight bars, the third only when it is busiest.
                if number == 0 or bar >= 8 * number:
                    pen(PLAYERS[name](note + 12 * up, long * BEAT, rng), bar, beat, size * touch, (-.2, .22, .4)[number])
        strings = picked(chords, *ring, rng)
        busy = ring[0] < .6
        for bar, name in enumerate(chords):
            low, chord = CHORDS[name]
            root, fifth = low if low > 37 else low + 12, low + 7 if low < 42 else low - 5
            pen(deep(root, (1 if busy else 2.6) * BEAT), bar, 0, .15)
            if sky == "dusk" or busy:
                pen(deep(fifth, 1.2 * BEAT), bar, 2.5, .1)
            for beat, pick, size in DUSK if sky == "dusk" or busy else NIGHT:
                pen(strings[chord[pick]][rng.integers(3)], bar, beat, .13 * size * rng.uniform(.85, 1), .35)
            if voices:
                pen(choir(chord, 4 * BEAT + .9, .85), bar, 0, voices)
            if step:
                step(pen, rng, bar)
        return room(out, rng, *echo, wrap=True)
    return play


for island, (melody, chords, skies) in ISLANDS.items():
    for sky, parts in skies.items():
        SOUNDS[f"{island}_{sky}"] = ("loop", evening(melody, chords, sky, *parts))
