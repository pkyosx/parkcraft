# id: ninetynine-saver
# name: 存糧派
# game: ninetynine
# style: 先出最大的普通牌，把功能牌留到非用不可；用的時候盡量把點數壓低

POINTS = {"2": 2, "3": 3, "6": 6, "7": 7, "8": 8, "9": 9, "A": 1}

def points(card):
    """How much a plain card adds, or 0 for a card that helps."""
    return 0 if card == "AS" else POINTS.get(card[:-1], 0)

# What to give up first once no plain card fits.
ORDER = ["Q", "10", "A", "J", "4", "5", "K"]

def play(view):
    actions = view["legal_actions"]
    plain = [a for a in actions if points(a["card"])]
    if plain:
        return max(plain, key=lambda a: points(a["card"]))
    first = min(actions, key=lambda a: (ORDER.index(a["card"][:-1]), a.get("change", 0)))
    same = [a for a in actions if a["card"] == first["card"] and a.get("change", 0) == first.get("change", 0)]
    return same[view["seed"] % len(same)]
