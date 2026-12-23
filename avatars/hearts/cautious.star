# id: hearts-cautious
# name: 謹慎派
# game: hearts
# style: 不記牌：出不會贏的牌裡最大的一張，跟不上花色就丟最危險的牌

RANKS = ["2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"]

def rank(card):
    return RANKS.index(card[:-1])

def danger(card):
    if card == "QS":
        return 100
    if card[-1] == "H":
        return 50 + rank(card)
    return rank(card)

def play(view):
    state = view["state"]
    if view["phase"] == "pass":
        worst = sorted(state["hand"], key=danger, reverse=True)
        return {"type": "pass", "cards": worst[:3]}

    cards = [action["card"] for action in view["legal_actions"]]
    trick = state["current_trick"]
    if not trick:
        return {"type": "play", "card": min(cards, key=rank)}

    led = trick[0]["card"][-1]
    if cards[0][-1] != led:
        return {"type": "play", "card": max(cards, key=danger)}

    highest = max([rank(p["card"]) for p in trick if p["card"][-1] == led])
    safe = [card for card in cards if rank(card) < highest]
    if safe:
        return {"type": "play", "card": max(safe, key=rank)}
    return {"type": "play", "card": min(cards, key=rank)}
