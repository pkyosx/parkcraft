#!/usr/bin/env python3
"""Writes web/art/held/*.svg: what a figure holds in its hand. (0,0) is the grip, in the units of kit/person.tsx.
Shapes and colours follow show/src/world/things.ts, so that a thing looks the same when caught and when carried.
No ids, gradients, clips or animation."""
import pathlib

OUT = pathlib.Path(__file__).resolve().parents[2] / "web/art/held"
INK = "#2a2147"


def num(v):
    return f"{v:.3f}".rstrip("0").rstrip(".")


def fill(color, d, rim=0, extra=""):
    edge = f' stroke="{INK}" stroke-opacity=".3" stroke-width="{num(rim)}" stroke-linejoin="round"' if rim else ""
    return f'<path fill="{color}"{edge}{extra} d="{d}"/>'


def line(color, width, d, extra=""):
    return f'<path fill="none" stroke="{color}" stroke-width="{num(width)}" stroke-linecap="round" stroke-linejoin="round"{extra} d="{d}"/>'


def dot(color, x, y, r, tall=None, rim=0, extra=""):
    edge = f' stroke="{INK}" stroke-opacity=".3" stroke-width="{num(rim)}"' if rim else ""
    return f'<ellipse fill="{color}"{edge}{extra} cx="{num(x)}" cy="{num(y)}" rx="{num(r)}" ry="{num(r if tall is None else tall)}"/>'


def eye(x, y, r=8):
    return dot("#fff", x, y, r) + dot(INK, x + r * 0.25, y, r * 0.55)


def placed(scale, turn, gx, gy, parts):
    """Puts the point (gx, gy) of a drawing on the grip, turned and scaled about it."""
    spin = f"rotate({turn}) " if turn else ""
    return f'<g transform="{spin}scale({num(scale)}) translate({num(-gx)} {num(-gy)})">{"".join(parts)}</g>'


RIM = 2.4  # width of the faint edge, in grip units


def fish(w, h, back, belly, fin, scale, more=()):
    """Looks right, as in things.ts; held by the tail, it hangs head down."""
    r = RIM / scale
    parts = [
        fill(fin, f"M{num(-w*.7)} 0L{num(-w*1.2)} {num(-h*.85)}Q{num(-w)} 0 {num(-w*1.2)} {num(h*.85)}ZM{num(-w*.35)} {num(-h*.7)}Q0 {num(-h*1.75)} {num(w*.35)} {num(-h*.75)}ZM{num(-w*.1)} {num(h*.7)}L{num(-w*.35)} {num(h*1.4)}L{num(w*.2)} {num(h*.75)}Z", r),
        fill(back, f"M{num(-w*.8)} 0Q{num(-w*.2)} {num(-h*1.35)} {num(w*.55)} {num(-h*.75)}Q{num(w*.95)} {num(-h*.4)} {num(w)} 0Q{num(w*.95)} {num(h*.4)} {num(w*.55)} {num(h*.75)}Q{num(-w*.2)} {num(h*1.35)} {num(-w*.8)} 0Z", r),
        fill(belly, f"M{num(-w*.7)} {num(h*.08)}Q{num(w*.2)} {num(h*.5)} {num(w*.97)} {num(h*.12)}Q{num(w*.9)} {num(h*.45)} {num(w*.55)} {num(h*.75)}Q{num(-w*.15)} {num(h*1.3)} {num(-w*.7)} {num(h*.08)}Z"),
        *more,
        eye(w * .62, -h * .2, max(6, h * .2)),
    ]
    return placed(scale, 90, -w * .76, 0, parts)


def sardine():
    return fish(50, 17, "#5b8fc4", "#dfeaf5", "#4a76a8", .62)


def mackerel():
    return fish(62, 22, "#4f9a94", "#e4f1ea", "#e0b64c", .53, [line("#e8c65a", 5, "M-44 2Q0 -8 40 -2")])


def bream():
    return fish(62, 38, "#f07a72", "#ffd9d0", "#d95560", .52, [dot("#8fd0f0", x, y, 4) for x, y in [(-10, -18), (12, -24), (4, -4), (-26, -6)]])


def grouper():
    return fish(72, 40, "#9a5f45", "#e9c7a4", "#7a4635", .5, [dot("#6b3b2d", x, y, 7) for x, y in [(-34, -10), (-8, -26), (12, -8), (-14, 8), (26, -28), (-40, 8)]])


def tuna():
    return fish(84, 32, "#34548c", "#e3ebf4", "#e9bc4a", .48)


def flying():
    s = .52
    return (fish(62, 18, "#4a6fd0", "#e6ecff", "#7d9bf0", s)
            + placed(s, 90, -62 * .76, 0, [fill("#a9c0ff", "M14 -10Q-20 -74 -62 -62Q-40 -22 6 -4Z", RIM / s), line("#6f8de6", 4, "M8 -12L-44 -54M4 -8L-34 -32")]))


def moonfish():
    glow = dot("#fff4b4", 0, 25, 40, 44, extra=' fill-opacity=".28"') + dot("#fff4b4", 0, 25, 30, 35, extra=' fill-opacity=".35"')
    spark = "".join(fill("#fff", f"M{x} {y-7}q1 6 7 7q-6 1 -7 7q-1 -6 -7 -7q6 -1 7 -7Z") for x, y in [(-30, 14), (31, 42)])
    s = .48
    star = [fill("#fff", "M-14 -26q2 10 12 12q-10 2 -12 12q-2 -10 -12 -12q10 -2 12 -12Z")]
    return glow + fish(56, 42, "#ffe48a", "#fffbe0", "#f6bf4f", s, star) + spark


def squid():
    s = .55
    return placed(s, -90, 58, 4, [
        line("#e58aa4", 10, "M-22 6Q-54 -6 -74 4M-22 14Q-52 14 -72 26M-22 -4Q-50 -26 -70 -20M-22 20Q-44 36 -62 44"),
        fill("#f7b3c4", "M-30 -26H18Q50 -20 74 6Q50 30 18 36H-30Z", RIM / s),
        fill("#e58aa4", "M34 -18L58 -46L74 6L58 54L34 28Z", RIM / s),
        eye(-14, -8, 9), eye(-14, 18, 9)])


def puffer():
    s = .5
    r = RIM / s
    return placed(s, 90, -70, 0, [
        line("#b98d3c", 7, "M-46 -36L-58 -50M0 -52V-68M44 -36L56 -50M-50 34L-62 46M2 50V66M46 34L58 46"),
        fill("#d9ab4e", "M-50 0L-82 -20V20Z", r),
        dot("#eec566", 0, 0, 54, 50, rim=r),
        fill("#fff6df", "M-50 14Q0 34 50 14Q36 50 0 50Q-36 50 -50 14Z"),
        *[dot("#a87a35", x, y, 6) for x, y in [(-20, -26), (6, -34), (-6, -12)]],
        eye(28, -10, 11), line("#a87a35", 5, "M48 6Q54 10 48 14")])


def flounder():
    s = .42
    r = RIM / s
    return placed(s, 90, -88, 0, [
        fill("#8a6a3c", "M-84 0L-104 -22V22Z", r),
        fill("#8a6a3c", "M-74 0Q-10 -72 72 0Q-10 72 -74 0Z", r),
        fill("#b58d55", "M-60 0Q-8 -48 66 0Q-8 48 -60 0Z"),
        *[dot("#8a6a3c", x, y, 6) for x, y in [(-26, -10), (2, 14), (10, -16), (-10, 6)]],
        eye(40, -10, 8), eye(46, 10, 8)])


def eel():
    s = .46
    return placed(s, 90, -72, 17, [
        line(INK, 24 + 2 * RIM / s, "M-76 18Q-50 -34 -18 0T44 6Q60 4 66 -10", ' stroke-opacity=".3"'),
        line("#3f4a63", 24, "M-76 18Q-50 -34 -18 0T44 6Q60 4 66 -10"),
        line("#d8d3b8", 7, "M-68 20Q-48 -20 -18 8T44 14"),
        eye(66, -14, 7)])


def sunfish():
    """On the palm and upright: hung by its tail it no longer reads as a sunfish."""
    s = .36
    r = RIM / s
    return placed(s, 0, -10, 90, [
        fill("#7d93ad", "M-30 -40Q-24 -82 -8 -96Q8 -74 16 -40ZM-30 40Q-24 82 -8 96Q8 74 16 40Z", r),
        fill("#7d93ad", "M-40 -38Q-74 -40 -66 -22Q-86 -10 -68 0Q-86 10 -66 22Q-74 40 -40 38Z", r),
        dot("#a7bace", 0, 0, 55, 55, rim=r),
        fill("#dfe8f0", "M-20 42Q30 46 52 12Q30 26 -30 28Z"),
        fill("#7d93ad", "M-6 0Q14 -8 16 8Q4 20 -6 0Z"),
        eye(30, -14, 10), line("#56687f", 5, "M46 8Q52 10 50 16")])


def boot():
    """Carried on the palm, so that whoever lives inside can look out."""
    s = .46
    r = RIM / s
    crab = [
        dot("#e8b07a", -18, -76, 22, 18, rim=r), line("#b9774a", 4, "M-30 -76Q-28 -90 -14 -88Q-4 -82 -10 -74Q-18 -70 -20 -78"),
        line("#e85d48", 6, "M2 -62V-86M16 -62V-84"), eye(2, -91, 8), eye(17, -89, 8),
        fill("#f0604f", "M26 -66Q52 -74 50 -96L40 -84L32 -98Q18 -84 26 -66Z", r),
    ]
    return placed(s, 0, 8, 52, [
        *crab,
        fill("#8a5a3c", "M-34 -58H20V10Q58 12 62 44H-34Z", r),
        fill("#5b3a2a", "M-38 42H66V58H-38Z", r),
        fill("#a9744f", "M-40 -64H26V-44H-40Z", r),
        line("#ffe9c4", 5, "M2 -30H20M2 -12H20"),
        line("#f0604f", 7, "M-30 -66Q-36 -52 -26 -48")])


def key():
    s = .52
    ring = "M-62 0a26 26 0 1 0 52 0a26 26 0 1 0 -52 0"
    return placed(s, 90, 8, 0, [
        line(INK, 15 + 2 * RIM / s, "M-10 0H66M40 0V24M62 0V28" + ring, ' stroke-opacity=".3"'),
        line("#a5623a", 15, "M-10 0H66M40 0V24M62 0V28"),
        line("#c47a48", 15, ring),
        dot("#e0a06a", 16, -2, 5, 3)])


def bottle():
    s = .5
    r = RIM / s
    return placed(s, -90, 54, 0, [
        fill("#7fd3c0", "M-62 -26H20Q34 -26 40 -12H64V12H40Q34 26 20 26H-62Q-72 0 -62 -26Z", r),
        fill("#fff4dc", "M-48 -14H12V14H-48Z"),
        line("#c9a26a", 4, "M-38 -5H0M-38 5H-10"),
        line("#fff", 4, "M-52 -20H10", ' stroke-opacity=".6"'),
        fill("#a8714b", "M62 -10H82V10H62Z", r)])


def shell():
    s = .5
    r = RIM / s
    return placed(s, 0, 0, 40, [
        fill("#e89a78", "M-30 34H30L24 50H-24Z", r),
        fill("#ffc4a3", "M0 44Q-70 20 -62 -20Q-58 -40 -40 -36Q-38 -56 -18 -48Q0 -68 18 -48Q38 -56 40 -36Q58 -40 62 -20Q70 20 0 44Z", r),
        line("#fff1e4", 6, "M0 34V-48M-6 34L-28 -40M6 34L28 -40M-12 32L-50 -20M12 32L50 -20")])


def skewer():
    piece = lambda x, y: dot("#b9713a", x, y, 14, 10, rim=RIM) + line("#6b3b22", 3, f"M{x-7} {y-4}L{x-3} {y+5}M{x+3} {y-6}L{x+7} {y+3}")
    return line(INK, 5 + 2 * RIM, "M-2 14L13 -66", ' stroke-opacity=".3"') + line("#c99a5b", 5, "M-2 14L13 -66") + piece(3, -18) + piece(7, -35) + piece(10, -52)


def cookie():
    """Takoyaki in their boat, on the palm, with the pick to the front."""
    s = .46
    r = RIM / s
    return placed(s, 0, 0, 44, [
        *[dot("#d08a3e", x, -6, 25, rim=r) + dot("#6b3420", x, -16, 19, 11) for x in (-38, 2, 40)],
        line("#fff4d0", 5, "M-52 -20Q-40 -10 -28 -22M-12 -20Q0 -10 14 -22M28 -20Q40 -10 52 -22"),
        line("#a8714b", 5, "M44 -14L66 -62"),
        fill("#e9c48f", "M-72 6H72L54 48H-54Z", r)])


def omelet():
    """On the palm, folded, with the filling to the front."""
    s = .46
    r = RIM / s
    return placed(s, 0, 0, 44, [
        fill("#e0a02f", "M-74 -14Q0 -52 74 -14Q62 46 0 48Q-62 46 -74 -14Z", r),
        fill("#ffd95e", "M-68 -14Q0 -46 68 -14Q56 36 0 38Q-56 36 -68 -14Z"),
        line("#4fae6a", 6, "M-36 -8L-26 -2M-6 10L4 4M28 -10L38 -4M-22 20L-14 14M20 22L28 16"),
        line("#c9503a", 7, "M-50 2Q-34 18 -18 4T14 -6T48 8")])


def corn():
    """Upright on its stick."""
    s = .52
    return placed(s, -80, -70, 0, [
        line(INK, 9 + 2 * RIM / s, "M-94 0H-50", ' stroke-opacity=".3"'),
        line("#c99a5b", 9, "M-94 0H-50"),
        fill("#e8a92e", "M-58 -24Q20 -36 72 0Q20 36 -58 24Z", RIM / s),
        line("#ffdf73", 7, "M-46 -13H34M-48 0H52M-46 13H34"),
        line("#a8641f", 5, "M-28 -24V24M-6 -26V26M16 -24V24M38 -17V17")])


def mochi():
    """Three on a leaf, on the palm."""
    s = .46
    r = RIM / s
    balls = [(-34, 10, "#ffc4d2"), (34, 10, "#cfe8b4"), (0, -20, "#fffaf0")]
    return placed(s, 0, 0, 46, [
        fill("#8fb67a", "M-78 28Q0 6 78 28Q0 60 -78 28Z", r),
        *[dot(color, x, y, 32, 26, rim=r) + dot("#fff", x - 10, y - 10, 8, 5) for x, y, color in balls]])


def gift():
    """Hangs by the loop of its ribbon."""
    return (line("#e2586a", 5, "M0 24C-20 12 -14 -8 0 -6C14 -8 20 12 0 24")
            + fill("#5fc7b0", "M-24 28H24V60Q24 64 20 64H-20Q-24 64 -24 60Z", RIM)
            + fill("#7fd8c4", "M-28 20H28V32H-28Z", RIM)
            + fill("#ff7d61", "M-6 20H6V64H-6Z")
            + fill("#ff7d61", "M0 23Q-20 8 -22 19Q-20 28 0 23ZM0 23Q20 8 22 19Q20 28 0 23Z", RIM)
            + dot("#e2586a", 0, 23, 5))


def rod():
    """Upright in the hand, leaning to +x. Butt to tip is under 200."""
    pole = "M-5 14Q22 -70 76 -166"
    return (line(INK, 6 + 2 * RIM, pole, ' stroke-opacity=".3"') + line("#8a5636", 6, pole)
            + line("#fffaf0", 1.6, "M76 -166Q92 -138 86 -104")
            + line("#ffc862", 11, "M-5 14L5 -18")
            + line("#d99a3c", 11, "M-2 5L-1 3M2 -9L3 -11")
            + dot("#7f8aa6", 16, -16, 9, rim=RIM) + dot("#e8ecf6", 16, -16, 4) + line("#4a4460", 3, "M16 -16L24 -9")
            + dot("#fffaf0", 86, -97, 8, rim=RIM) + fill("#ff5a4d", "M78 -97a8 8 0 0 1 16 0Z")
            + line("#4a4460", 2.5, "M86 -105v-7"))


# name -> view box. Everything but the rod shares one, so that it can be placed without a table.
SMALL = (-50, -80, 100, 160)
BOXES = {"rod": (-20, -180, 130, 200)}
ITEMS = [sardine, mackerel, squid, puffer, grouper, bream, flying, flounder, eel, tuna, sunfish, moonfish,
         boot, key, bottle, shell, skewer, cookie, omelet, corn, mochi, gift, rod]

OUT.mkdir(parents=True, exist_ok=True)
for draw in ITEMS:
    x, y, w, h = BOXES.get(draw.__name__, SMALL)
    (OUT / f"{draw.__name__}.svg").write_text(
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{x} {y} {w} {h}" width="{w}" height="{h}">{draw()}</svg>\n')
print(len(ITEMS))
