# id: ninetynine-pusher
# name: 推崖派
# game: ninetynine
# style: 手上有兩張以上功能牌，就把點數一口氣推到 99 邊緣，再用 5 和 4 把難題丟給別人

POINTS = {"2": 2, "3": 3, "6": 6, "7": 7, "8": 8, "9": 9, "A": 1}
KEEP = {"K": 0, "Q": 1, "10": 2, "4": 3, "5": 4, "J": 5, "A": 6}

def points(card):
    """How much a plain card adds, or 0 for a card that helps."""
    return 0 if card == "AS" else POINTS.get(card[:-1], 0)

def after(total, action):
    card = action["card"]
    if card == "AS":
        return 0
    if card[0] == "K":
        return 99
    return max(0, total + points(card) + action.get("change", 0))

def play(view):
    state, actions = view["state"], view["legal_actions"]
    total = state["total"]
    helpers = len([c for c in state["hand"] if not points(c)])

    if total >= 88:
        # On the edge already: keep it there and choose who has to deal with it.
        named = [a for a in actions if "target" in a]
        plain = [a for a in actions if points(a["card"])]
        if plain:
            return max(plain, key=lambda a: points(a["card"]))
        if named:
            return named[view["seed"] % len(named)]
    elif helpers >= 2:
        pushes = [a for a in actions if after(total, a) >= 88]
        if pushes:
            return max(pushes, key=lambda a: (after(total, a), points(a["card"])))

    plain = [a for a in actions if points(a["card"])]
    if plain:
        return max(plain, key=lambda a: points(a["card"]))
    return min(actions, key=lambda a: (KEEP[a["card"][:-1]], -after(total, a)))
