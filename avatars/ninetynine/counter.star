# id: ninetynine-counter
# name: 算牌派
# game: ninetynine
# style: 記住每一張用過的牌，算出下一位接不了牌的機率，再和自己功能牌的價值比較

POINTS = {"2": 2, "3": 3, "6": 6, "7": 7, "8": 8, "9": 9, "A": 1}
DECK = [rank + suit for suit in "CDSH".elems() for rank in ["2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"]]
# What it is worth to hold 0 to 5 cards that help. The first ones matter most.
WORTH = [0, 54, 96, 131, 160, 182]
# How dear each kind is, on top of that.
EXTRA = {"K": 0, "J": 3, "4": 3, "5": 5, "10": 4, "Q": 6, "A": 6}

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

def unseen(state):
    """Every card that may be in another hand or in the draw pile."""
    burnt, pile, left = {}, [], 32
    outs = {o["after"]: o["cards"] for o in state["outs"]}
    for number, p in enumerate(state["history"]):
        if points(p["card"]):
            pile.append(p["card"])
        else:
            burnt[p["card"]] = True
        if left == 0:
            left, pile = len(pile), []
        left -= 1
        for card in outs.get(number + 1, []):
            if points(card):
                pile.append(card)
            else:
                burnt[card] = True
    return [c for c in DECK if c not in burnt and c not in pile and c not in state["hand"]]

def stuck(total, cards):
    """The chance, in percent, that five of these cards all go past 99."""
    bad = len([c for c in cards if points(c) > 99 - total])
    chance = 100.0
    for n in range(5):
        chance = chance * max(0, bad - n) / (len(cards) - n)
    return chance

def play(view):
    state, actions = view["state"], view["legal_actions"]
    total, cards = state["total"], unseen(state)
    helpers = len([c for c in state["hand"] if not points(c)])
    share = len([c for c in cards if not points(c)]) * 1.0 / len(cards)

    # Whoever has just used cards that help is likely to be short of them.
    spent = [0, 0, 0, 0]
    for p in state["history"][-10:]:
        if not points(p["card"]):
            spent[p["seat"] - 1] += 1

    def value(action):
        card, count = action["card"], after(total, action)
        gain = stuck(count, cards) * 0.9
        if "target" in action:
            gain += 2 * spent[action["target"] - 1]
        if points(card):
            return gain + points(card)
        kept = WORTH[helpers - 1] + share * (WORTH[helpers] - WORTH[helpers - 1])
        # The count comes back to me sooner or later, so a low one is worth something.
        relief = (total - count) * 0.4
        return gain + kept - WORTH[helpers] - EXTRA[card[:-1]] + relief

    # Among equals the seed decides, or the lowest seat would be named every time.
    turn = view["seed"] % len(actions)
    return max(actions[turn:] + actions[:turn], key=value)
