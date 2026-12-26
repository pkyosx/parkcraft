"""Tries rules for ninety-nine on the built-in avatars, much faster than the server.

python3 examples/ninetynine_sim.py 1000 counter saver pusher random
python3 examples/ninetynine_sim.py 1000 saver saver saver saver --restart 0 --keep-helpers

The .star files run as Python here, so results are close to the server's, not the same.
"""
import argparse
import random
import re
from collections import Counter
from pathlib import Path

AVATARS = Path(__file__).resolve().parent.parent / "avatars" / "ninetynine"
RANKS = ["2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"]
POINTS = {"2": 2, "3": 3, "6": 6, "7": 7, "8": 8, "9": 9, "A": 1}


def points(card):
    return 0 if card == "AS" else POINTS.get(card[:-1], 0)


def load(name):
    source = re.sub(r'"(\w+)"\.elems\(\)', r'"\1"', (AVATARS / f"{name}.star").read_text())
    scope = {}
    exec(source, scope)
    return scope["play"]


def after(total, action):
    card = action["card"]
    if card == "AS":
        return 0
    if card[0] == "K":
        return 99
    return max(0, total + points(card) + action.get("change", 0))


def choices(card, others):
    extra = {"10": [{"change": 10}, {"change": -10}], "Q": [{"change": 20}, {"change": -20}],
             "5": [{"target": seat + 1} for seat in others]}.get(card[:-1], [{}])
    return [{"type": "play", "card": card, **more} for more in extra]


def play(players, start, restart, keep_helpers):
    deck = [rank + suit for suit in "CDSH" for rank in RANKS]
    random.shuffle(deck)
    hands, deck = [sorted(deck[i * 5:i * 5 + 5]) for i in range(4)], deck[20:]
    used, outs, history = [], [], []
    alive = [0, 1, 2, 3]
    total, direction, shuffles, seat = start, 1, 0, random.randrange(4)
    first = seat

    def following(seat):
        while True:
            seat = (seat + direction) % 4
            if seat in alive:
                return seat

    def discard(cards):
        used.extend(card for card in cards if keep_helpers or points(card))

    while len(alive) > 1 and len(history) < 600:
        others = [other for other in alive if other != seat]
        legal = [a for card in hands[seat] for a in choices(card, others) if after(total, a) <= 99]
        if not legal:
            outs.append({"seat": seat + 1, "total": total, "cards": hands[seat], "after": len(history)})
            discard(hands[seat])
            hands[seat], total = [], restart
            alive.remove(seat)
            seat = following(seat)
            continue
        action = players[seat]({
            "you": seat + 1, "turn": len(history) + 1, "seed": random.getrandbits(31), "legal_actions": legal,
            "state": {"hand": list(hands[seat]), "total": total, "direction": direction, "alive": [s + 1 for s in alive],
                      "card_counts": [len(hand) for hand in hands], "draw_left": len(deck), "shuffles": shuffles,
                      "history": history, "outs": outs}})
        card, total = action["card"], after(total, action)
        history.append({"seat": seat + 1, "card": card, "total": total})
        hands[seat].remove(card)
        discard([card])
        if not deck:
            deck, used = used, []
            random.shuffle(deck)
            shuffles += 1
        hands[seat] = sorted(hands[seat] + [deck.pop()])
        if card[0] == "4":
            direction = -direction
        seat = action["target"] - 1 if "target" in action else following(seat)
    return alive, first, len(history), [out["after"] for out in outs]


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("games", type=int)
    parser.add_argument("avatars", nargs=4, choices=sorted(path.stem for path in AVATARS.glob("*.star")))
    parser.add_argument("--start", type=int, default=0, help="the count at the deal")
    parser.add_argument("--restart", type=int, default=50, help="the count after somebody is out")
    parser.add_argument("--keep-helpers", action="store_true", help="helping cards are shuffled back too")
    parser.add_argument("--seed", type=int, default=1)
    options = parser.parse_args()
    random.seed(options.seed)
    scripts = {name: load(name) for name in options.avatars}
    wins, seats, order, lengths, outs = Counter(), Counter(), Counter(), [], [[], [], []]
    single, firsts = 0, []
    for _ in range(options.games):
        names = random.sample(options.avatars, 4)
        alive, first, length, gone = play([scripts[name] for name in names], options.start, options.restart, options.keep_helpers)
        lengths.append(length)
        firsts.append(100 * gone[0] / length if gone else 100)
        for place, number in enumerate(gone):
            outs[place].append(number)
        if len(alive) == 1:
            single += 1
            wins[names[alive[0]]] += 1
            seats[alive[0] + 1] += 1
            order[(alive[0] - first) % 4 + 1] += 1
    middle = lambda values: sorted(values)[len(values) // 2] if values else None
    share = lambda counts: {key: f"{100 * counts[key] / options.games:.1f}%" for key in sorted(counts)}
    print("one winner", f"{100 * single / options.games:.1f}%", "| plays: median", middle(lengths), "most", max(lengths))
    print("players out after play (median)", [middle(values) for values in outs], "| first one out at", f"{middle(firsts):.0f}%", "of the match")
    print("wins by avatar", {name: f"{100 * wins[name] / options.games / options.avatars.count(name):.1f}%" for name in sorted(scripts)})
    print("wins by seat", share(seats), "| by order of play", share(order))


if __name__ == "__main__":
    main()
