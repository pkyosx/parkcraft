# id: hearts-moon
# name: 攬月派
# game: hearts
# style: 手牌夠強就搶下全部 26 分，讓其他三家各扣 26 分；把握不夠或有人先拿到分數，就改為躲分

RANKS = ["2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"]
CARDS = [value + suit for suit in ["C", "D", "S", "H"] for value in RANKS]
NUMBER = {card: n for n, card in enumerate(CARDS)}
OPENING = NUMBER["2C"]
QUEEN = NUMBER["QS"]
SPADES, HEARTS = 2, 3
RESERVE = 25000

# Chances of taking all points that are worth the risk.
PASS_FOR_IT = 0.55
GO_FOR_IT = 0.6
# Every point already taken makes giving up dearer.
PER_POINT = 0.02

def by_suit(cards):
    return [[c for c in sorted(cards) if c // 13 == suit] for suit in range(4)]

def points_of(card):
    return 13 if card == QUEEN else int(card // 13 == HEARTS)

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
        total = 0
        for s in seats:
            total += room[s]
        seed = (seed * 1103515245 + 12345) % 2147483648
        pick = (seed >> 8) % total
        for s in seats:
            pick -= room[s]
            if pick < 0:
                hands[s][suit].append(card)
                room[s] -= 1
                break
    return [[sorted(cards) for cards in hand] for hand in hands], seed

def lowest(hand, suits):
    best = -1
    for suit in suits:
        for card in hand[suit]:
            if card != QUEEN and (best < 0 or card % 13 < best % 13):
                best = card
            if card != QUEEN:
                break
    return best

def duck(hand, led, highest, points, last, opening):
    """An opponent avoids points and hands them to whoever wins the trick."""
    cards = hand[led]
    if cards:
        safe = -1
        for card in cards:
            if card < highest:
                safe = card
        if led == SPADES and highest > QUEEN and QUEEN in cards:
            return QUEEN
        if safe >= 0 and not (last and points == 0 and cards[-1] != QUEEN):
            return safe
        return cards[-1] if last and cards[-1] != QUEEN else cards[0]
    if not opening:
        if QUEEN in hand[SPADES]:
            return QUEEN
        if hand[HEARTS]:
            return hand[HEARTS][-1]
    best = -1
    for suit in hand[:3]:
        if suit and suit[-1] != QUEEN and (best < 0 or suit[-1] % 13 > best % 13):
            best = suit[-1]
    if best >= 0:
        return best
    return QUEEN if QUEEN in hand[SPADES] else hand[HEARTS][-1]

def lead_low(hand, broken):
    card = lowest(hand, range(4) if broken else range(3))
    if card < 0:
        card = hand[HEARTS][0] if hand[HEARTS] else QUEEN
    return card

def rival(hands, me, suit):
    top = -1
    for seat in range(4):
        if seat != me and hands[seat][suit]:
            top = max(top, hands[seat][suit][-1])
    return top

def lead_high(hands, me, broken):
    mine = hands[me]
    best, length = -1, 0
    for suit in range(4):
        cards = mine[suit]
        if len(cards) > length and (suit != HEARTS or broken) and cards[-1] > rival(hands, me, suit):
            best, length = cards[-1], len(cards)
    return best if best >= 0 else lead_low(mine, broken)

def grab(hands, me, led, highest, last):
    """I win every trick I can and otherwise shed small cards."""
    cards = hands[me][led]
    if not cards:
        card = lowest(hands[me], range(3))
        if card >= 0:
            return card
        return QUEEN if QUEEN in hands[me][SPADES] else hands[me][HEARTS][0]
    if cards[-1] < highest:
        return cards[1] if cards[0] == QUEEN and len(cards) > 1 else cards[0]
    if last:
        for card in cards:
            if card > highest:
                return card
    return cards[-1]

def sweep(hands, me, seat, card, plays, broken, left, got):
    """Plays the hand out with me after every point. 1 if I get all of them."""
    count, led, highest, winner, points = 0, -1, -1, -1, 0
    for s, c in plays:
        if count == 0:
            led = c // 13
        count += 1
        points += points_of(c)
        if c // 13 == led and c > highest:
            highest, winner = c, s
    while True:
        suit = card // 13
        hands[seat][suit].remove(card)
        left -= 1
        if count == 0:
            led = suit
        count += 1
        if suit == HEARTS:
            broken = True
            points += 1
        elif card == QUEEN:
            broken = True
            points += 13
        if suit == led and card > highest:
            highest, winner = card, seat
        if count == 4:
            if points:
                if winner != me:
                    return 0
                got += points
                if got == 26:
                    return 1
            seat, count, highest, points = winner, 0, -1, 0
            card = lead_high(hands, me, broken) if seat == me else lead_low(hands[seat], broken)
        else:
            seat = (seat + 1) % 4
            if seat == me:
                card = grab(hands, me, led, highest, count == 3)
            else:
                card = duck(hands[seat], led, highest, points, count == 3, left > 48)

def pass_high(hand):
    small_spades = len([c for c in hand if c // 13 == SPADES and c < QUEEN])

    def burden(card):
        suit, high = card // 13, card % 13
        if suit == SPADES:
            if card < QUEEN:
                return -20
            return -10 if small_spades >= 4 else 40 + (20 if card == QUEEN else high)
        length = len([c for c in hand if c // 13 == suit])
        return high + (6 if suit == HEARTS else 0) + (8 if suit != HEARTS and length <= 3 else 0)

    return sorted(hand, key=burden, reverse=True)[:3]

def pass_low(hand):
    """Keeps what wins tricks: high cards and long suits."""
    suits = by_suit(hand)

    def keep(card):
        suit = card // 13
        return card % 13 + 2 * len(suits[suit]) - (5 if suit == HEARTS else 0) + (20 if card == QUEEN else 0)

    return sorted(hand, key=keep)[:3]

def chance_after_pass(hand, sent, me, seed):
    kept = [c for c in hand if c not in sent]
    left_seat, right = (me + 1) % 4, (me + 3) % 4
    known = [(left_seat, c) for c in sent]
    unknown = [c for c in range(52) if c not in hand]
    need = [13] * 4
    need[me] = 0
    # My right neighbour gives me three of these, most likely high ones.
    need[right] = 16
    missing = [[False] * 4 for _ in range(4)]
    won, tried, dearest = 0, 0, 20000
    while tried < 100:
        before = steps_left()
        if before < RESERVE + dearest * 5 // 4:
            break
        hands, seed = deal(unknown, known, need, missing, seed)
        theirs = [c for suit in hands[right] for c in suit]
        given = pass_high(theirs)
        hands[right] = by_suit([c for c in theirs if c not in given])
        hands[me] = by_suit(kept + given)
        first = [s for s in range(4) if OPENING in hands[s][0]][0]
        won += sweep(hands, me, first, OPENING, [], False, 52, 0)
        tried += 1
        dearest = max(dearest, before - steps_left())
    return won / tried

def best_sweep(view, hand, options, seen, plays):
    """The card that most often leads to all 26 points, and how often."""
    state, me = view["state"], view["you"] - 1
    missing = [[False] * 4 for _ in range(4)]
    for trick in [past["plays"] for past in state["past_tricks"]] + [state["current_trick"]]:
        for p in trick:
            led = NUMBER[trick[0]["card"]] // 13
            if NUMBER[p["card"]] // 13 != led:
                missing[p["seat"] - 1][led] = True
    known = [((me + 1) % 4, NUMBER[card]) for card in state["sent"] if NUMBER[card] not in seen]
    given = [card for _, card in known]
    unknown = [c for c in range(52) if c not in seen and c not in hand and c not in given]
    unknown = sorted(unknown, key=lambda c: -len([s for s in range(4) if s != me and missing[s][c // 13]]))
    need = list(state["card_counts"])
    left = len(hand)
    for seat in range(4):
        left += need[seat] if seat != me else 0
    need[me] = 0
    mine = by_suit(hand)

    # Neighbouring cards are worth the same, so one of them is enough.
    out = unknown + given
    distinct = []
    for card in sorted(options):
        if distinct and distinct[-1] // 13 == card // 13 and QUEEN not in (card, distinct[-1]):
            if not [c for c in out if c > distinct[-1] and c < card]:
                continue
        distinct.append(card)

    won = [0] * len(distinct)
    tried, seed, dearest = 0, view["seed"], 9000 * len(distinct)
    while tried < 150:
        before = steps_left()
        if before < RESERVE + dearest * 5 // 4:
            break
        hands, seed = deal(unknown, known, need, missing, seed)
        hands[me] = mine
        for i, card in enumerate(distinct):
            copies = [[list(suit) for suit in one] for one in hands]
            won[i] += sweep(copies, me, me, card, plays, state["hearts_broken"], left, state["points_taken"][me])
        tried += 1
        dearest = max(dearest, before - steps_left())
        if tried == 12 and max(won) == 0:
            break
    best = max(range(len(distinct)), key=lambda i: won[i])
    return distinct[best], won[best] / max(tried, 1)

def safest(hand, options, seen, plays):
    unseen = by_suit([c for c in range(52) if c not in seen and c not in hand])
    queen_out = QUEEN in unseen[SPADES]

    def above(card):
        return len([c for c in unseen[card // 13] if c > card])

    if not plays:
        def risk(card):
            suit = card // 13
            higher = above(card)
            score = 3 * (len(unseen[suit]) - higher) - higher
            if not unseen[suit]:
                score += 40
            if suit == SPADES and queen_out:
                score += 60 if card > QUEEN else -15
            if card == QUEEN:
                score += 80
            return score + (6 if suit == HEARTS else 0)
        return min(options, key=risk)

    led = plays[0][1] // 13
    if options[0] // 13 != led:
        def relief(card):
            if card == QUEEN:
                return 200
            if card // 13 == SPADES and queen_out and card > QUEEN:
                return 100 + card
            return (40 if card // 13 == HEARTS else 0) + 3 * (card % 13) - 4 * above(card)
        return max(options, key=relief)

    highest, points = -1, 0
    for _, card in plays:
        points += points_of(card)
        if card // 13 == led:
            highest = max(highest, card)
    under = [c for c in options if c < highest]
    if QUEEN in under:
        return QUEEN
    others = [c for c in options if c != QUEEN] or options
    last = len(plays) == 3
    if last and (points == 0 or not under):
        return max(others)
    return max(under) if under else min(others)

def play(view):
    state, me = view["state"], view["you"] - 1
    hand = [NUMBER[card] for card in state["hand"]]
    if view["phase"] == "pass":
        sent = pass_low(hand)
        if chance_after_pass(hand, sent, me, view["seed"]) < PASS_FOR_IT:
            sent = pass_high(hand)
        return {"type": "pass", "cards": [CARDS[c] for c in sent]}

    options = [NUMBER[action["card"]] for action in view["legal_actions"]]
    taken = state["points_taken"]
    if len(options) == 1 or taken[0] + taken[1] + taken[2] + taken[3] == 26:
        return view["legal_actions"][0]
    plays = [(p["seat"] - 1, NUMBER[p["card"]]) for p in state["current_trick"]]
    seen = [NUMBER[p["card"]] for past in state["past_tricks"] for p in past["plays"]] + [card for _, card in plays]
    if not [s for s in range(4) if s != me and taken[s] > 0]:
        card, chance = best_sweep(view, hand, options, seen, plays)
        if chance >= GO_FOR_IT - PER_POINT * taken[me]:
            return {"type": "play", "card": CARDS[card]}
    return {"type": "play", "card": CARDS[safest(hand, options, seen, plays)]}
