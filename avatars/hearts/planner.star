# id: hearts-planner
# name: 推演派
# game: hearts
# style: 猜測其他人可能的手牌，把每張可出的牌各打完很多次，選平均扣分最少的

RANKS = ["2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"]
SUITS = ["C", "D", "S", "H"]
CARDS = [value + suit for suit in SUITS for value in RANKS]
NUMBER = {card: n for n, card in enumerate(CARDS)}
QUEEN = NUMBER["QS"]
SPADES, HEARTS = 2, 3
RESERVE = 20000

def choose_pass(hand):
    small_spades = len([c for c in hand if 26 <= c and c < 36])

    def burden(card):
        suit, high = card // 13, card % 13
        if suit == SPADES:
            if high < 10:
                return -20
            return -10 if small_spades >= 4 else 40 + (20 if card == QUEEN else high)
        length = len([c for c in hand if c // 13 == suit])
        return high + (6 if suit == HEARTS else 0) + (8 if suit != HEARTS and length <= 3 else 0)

    return sorted(hand, key=burden, reverse=True)[:3]

def missing_suits(state):
    missing = [[False] * 4 for _ in range(4)]
    tricks = [past["plays"] for past in state["past_tricks"]] + [state["current_trick"]]
    for plays in tricks:
        for p in plays:
            led = NUMBER[plays[0]["card"]] // 13
            if NUMBER[p["card"]] // 13 != led:
                missing[p["seat"] - 1][led] = True
    return missing

def deal(unknown, known, need, missing, seed):
    """Gives the unknown cards to the other seats, honouring what is known."""
    hands = [[[], [], [], []] for _ in range(4)]
    room = list(need)
    for seat, card in known:
        hands[seat][card // 13].append(card)
        room[seat] -= 1
    # Cards that fewer seats can hold go first, so the rest always fits better.
    for card in unknown:
        suit = card // 13
        seats = [s for s in range(4) if room[s] > 0 and not missing[s][suit]]
        if not seats:
            seats = [s for s in range(4) if room[s] > 0]
        seed = (seed * 1103515245 + 12345) % 2147483648
        total = 0
        for s in seats:
            total += room[s]
        pick = (seed >> 8) % total
        for s in seats:
            pick -= room[s]
            if pick < 0:
                hands[s][suit].append(card)
                room[s] -= 1
                break
    return [[sorted(suit) for suit in hand] for hand in hands], seed

def follow(hand, led, highest, points, last):
    cards = hand[led]
    if cards:
        safe = -1
        for card in cards:
            if card < highest:
                safe = card
        if safe >= 0 and not (last and points == 0 and cards[-1] != QUEEN):
            if led == SPADES and highest > QUEEN and QUEEN in cards:
                return QUEEN
            return safe
        return cards[-1] if last and cards[-1] != QUEEN else cards[0]
    if QUEEN in hand[SPADES]:
        return QUEEN
    if hand[HEARTS]:
        return hand[HEARTS][-1]
    best, high = -1, -1
    for suit in hand:
        if suit and suit[-1] % 13 > high:
            best, high = suit[-1], suit[-1] % 13
    return best

def lead(hand, broken):
    best, low = -1, 99
    for suit in range(4):
        cards = hand[suit]
        if cards and (suit != HEARTS or broken):
            value = cards[0] % 13 + (13 if cards[0] == QUEEN else 0)
            if value < low:
                best, low = cards[0], value
    return best if best >= 0 else hand[HEARTS][0]

def finish(hands, me, first, plays, taken, broken, left):
    """Plays the hand out with simple habits and returns my penalty."""
    seat = me
    trick = list(plays)
    card = first
    while True:
        hands[seat][card // 13].remove(card)
        trick.append((seat, card))
        if card // 13 == HEARTS:
            broken = True
        left -= 1
        led = trick[0][1] // 13
        highest, winner, points = -1, -1, 0
        for s, c in trick:
            suit = c // 13
            if suit == led and c > highest:
                highest, winner = c, s
            if suit == HEARTS:
                points += 1
            elif c == QUEEN:
                points += 13
        if len(trick) == 4:
            taken[winner] += points
            if left == 0:
                break
            seat, trick = winner, []
            card = lead(hands[seat], broken)
        else:
            seat = (seat + 1) % 4
            card = follow(hands[seat], led, highest, points, len(trick) == 3)
    if 26 in taken:
        return 0 if taken[me] == 26 else 26
    return taken[me]

def play(view):
    state, me = view["state"], view["you"] - 1
    hand = [NUMBER[card] for card in state["hand"]]
    if view["phase"] == "pass":
        return {"type": "pass", "cards": [CARDS[c] for c in choose_pass(hand)]}
    options = [NUMBER[action["card"]] for action in view["legal_actions"]]
    if len(options) == 1:
        return view["legal_actions"][0]

    seen = [NUMBER[p["card"]] for past in state["past_tricks"] for p in past["plays"]]
    plays = [(p["seat"] - 1, NUMBER[p["card"]]) for p in state["current_trick"]]
    seen += [card for _, card in plays]
    missing = missing_suits(state)
    # The three cards I passed are still with my left neighbour until played.
    neighbour = (me + 1) % 4
    known = [(neighbour, NUMBER[card]) for card in state["sent"] if NUMBER[card] not in seen]
    given = [card for _, card in known]
    unknown = [c for c in range(52) if c not in seen and c not in hand and c not in given]
    unknown = sorted(unknown, key=lambda c: -len([s for s in range(4) if s != me and missing[s][c // 13]]))
    need = list(state["card_counts"])
    need[me] = 0
    mine = [[c for c in sorted(hand) if c // 13 == suit] for suit in range(4)]
    left = len(hand) + sum(need)

    totals = [0] * len(options)
    seed = view["seed"]
    # Hands of one turn all have the same length, so their costs are alike.
    dearest = 9000 * len(options)
    for _ in range(200):
        before = steps_left()
        if before < RESERVE + dearest * 5 // 4:
            break
        hands, seed = deal(unknown, known, need, missing, seed)
        hands[me] = mine
        for i, card in enumerate(options):
            copies = [[list(suit) for suit in one] for one in hands]
            totals[i] += finish(copies, me, card, plays, list(state["points_taken"]), state["hearts_broken"], left)
        dearest = max(dearest, before - steps_left())
    best = min(range(len(options)), key=lambda i: totals[i])
    return {"type": "play", "card": CARDS[options[best]]}

def sum(values):
    total = 0
    for value in values:
        total += value
    return total
