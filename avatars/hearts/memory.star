# id: hearts-memory
# name: 記牌派
# game: hearts
# style: 記住出過的牌：知道黑桃 Q 還在不在、哪些牌還會被壓過，並把短花色清空

RANKS = ["2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"]
SUITS = ["C", "D", "S", "H"]

def rank(card):
    return RANKS.index(card[:-1])

def choose_pass(hand):
    spades = [card for card in hand if card[-1] == "S"]
    low_spades = len([card for card in spades if rank(card) < 10])

    def burden(card):
        suit, high = card[-1], rank(card)
        if suit == "S":
            if high < 10:
                return -20
            # High spades are safe behind enough small ones.
            return -10 if low_spades >= 4 else 40 + (20 if card == "QS" else high)
        length = len([other for other in hand if other[-1] == suit])
        value = high + (6 if suit == "H" else 0)
        return value + (8 if suit != "H" and length <= 3 else 0)

    return sorted(hand, key=burden, reverse=True)[:3]

def play(view):
    state = view["state"]
    hand = state["hand"]
    if view["phase"] == "pass":
        return {"type": "pass", "cards": choose_pass(hand)}

    cards = [action["card"] for action in view["legal_actions"]]
    trick = state["current_trick"]
    seen = [p["card"] for past in state["past_tricks"] for p in past["plays"]] + [p["card"] for p in trick]
    unseen = {suit: [] for suit in SUITS}
    for suit in SUITS:
        for value in RANKS:
            card = value + suit
            if card not in seen and card not in hand:
                unseen[suit].append(rank(card))
    queen_out = "QS" not in seen and "QS" not in hand

    if not trick:
        def risk(card):
            suit, high = card[-1], rank(card)
            higher = len([r for r in unseen[suit] if r > high])
            lower = len([r for r in unseen[suit] if r < high])
            score = lower * 3 - higher
            if not unseen[suit]:
                score += 40
            if suit == "S" and queen_out:
                score += 60 if high > 10 else -15
            if card == "QS":
                score += 80
            if suit == "H":
                score += 6
            return score
        return {"type": "play", "card": min(cards, key=risk)}

    led = trick[0]["card"][-1]
    if cards[0][-1] != led:
        def relief(card):
            if card == "QS":
                return 200
            if card[-1] == "S" and queen_out and rank(card) > 10:
                return 100 + rank(card)
            suit = card[-1]
            covered = len([r for r in unseen[suit] if r > rank(card)])
            return (40 if suit == "H" else 0) + 3 * rank(card) - 4 * covered
        return {"type": "play", "card": max(cards, key=relief)}

    highest = max([rank(p["card"]) for p in trick if p["card"][-1] == led])
    points = len([p for p in trick if p["card"][-1] == "H"]) + (13 if "QS" in [p["card"] for p in trick] else 0)
    safe = [card for card in cards if rank(card) < highest]
    if "QS" in safe:
        return {"type": "play", "card": "QS"}
    last = len(trick) == 3
    others = [card for card in cards if card != "QS"] or cards
    if last and points == 0:
        return {"type": "play", "card": max(others, key=rank)}
    if safe:
        return {"type": "play", "card": max(safe, key=rank)}
    if last:
        return {"type": "play", "card": max(others, key=rank)}
    return {"type": "play", "card": min(others, key=rank)}
