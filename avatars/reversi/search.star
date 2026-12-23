# id: reversi-search
# name: 推算派
# game: reversi
# style: 輪流替雙方推算多步，額度允許就越算越深，殘局直接算到底

FULL = (1 << 64) - 1
INNER = 0x7e7e7e7e7e7e7e7e
CORNERS = (1 << 0) | (1 << 7) | (1 << 56) | (1 << 63)
# A square diagonal to a corner, paired with that corner.
RISKY = [(1 << 9, 1 << 0), (1 << 14, 1 << 7), (1 << 49, 1 << 56), (1 << 54, 1 << 63)]
SHIFTS = [(1, INNER), (7, INNER), (8, FULL), (9, INNER)]
ONES = [0]
for _ in range(12):
    ONES += [n + 1 for n in ONES]

def count(bits):
    n = 0
    while bits:
        n += ONES[bits & 4095]
        bits >>= 12
    return n

def moves(own, opp):
    found = 0
    for shift, mask in SHIFTS:
        near = opp & mask
        up = (own << shift) & near
        down = (own >> shift) & near
        for _ in range(5):
            up |= (up << shift) & near
            down |= (down >> shift) & near
        found |= (up << shift) | (down >> shift)
    return found & (FULL ^ (own | opp))

def flips(own, opp, disc):
    turned = 0
    for shift, mask in SHIFTS:
        near = opp & mask
        line = 0
        at = (disc << shift) & near
        while at:
            line |= at
            at <<= shift
            if at & own:
                turned |= line
            at &= near
        line = 0
        at = (disc >> shift) & near
        while at:
            line |= at
            at >>= shift
            if at & own:
                turned |= line
            at &= near
    return turned

def squares(bits):
    found = []
    while bits:
        low = bits & -bits
        found.append(low)
        bits ^= low
    return found

def read(view):
    own, opp, bit = 0, 0, 1
    mine = view["state"]["color"]
    for row in view["state"]["board"]:
        for square in row.elems():
            if square == mine:
                own |= bit
            elif square != ".":
                opp |= bit
            bit <<= 1
    return own, opp

def bit_of(action):
    return 1 << ((action["y"] - 1) * 8 + action["x"] - 1)

RESERVE = 20000
STOPPED = 10000000

def judge(own, opp):
    score = 8 * (count(moves(own, opp)) - count(moves(opp, own)))
    score += 60 * (count(own & CORNERS) - count(opp & CORNERS))
    for risky, corner in RISKY:
        if not (own | opp) & corner:
            if own & risky:
                score -= 25
            elif opp & risky:
                score += 25
    return score

def search(own, opp, depth, low, high, passed):
    if steps_left() < RESERVE:
        return STOPPED
    options = moves(own, opp)
    if not options:
        if passed:
            return 1000 * (count(own) - count(opp))
        value = search(opp, own, depth, -high, -low, True)
        return value if value == STOPPED else -value
    if depth == 0:
        return judge(own, opp)
    ordered = squares(options & CORNERS) + squares(options & (FULL ^ CORNERS))
    for disc in ordered:
        turned = flips(own, opp, disc)
        value = search(opp ^ turned, own | disc | turned, depth - 1, -high, -low, False)
        if value == STOPPED:
            return STOPPED
        low = max(low, -value)
        if low >= high:
            break
    return low

def play(view):
    legal = view["legal_actions"]
    if len(legal) == 1:
        return legal[0]
    own, opp = read(view)
    ranked = [(0, action) for action in legal]
    empty = 64 - count(own | opp)
    for depth in range(empty):
        scored = []
        low = -STOPPED + 1
        for _, action in ranked:
            disc = bit_of(action)
            turned = flips(own, opp, disc)
            value = search(opp ^ turned, own | disc | turned, depth, -STOPPED + 1, -low, False)
            if value == STOPPED:
                break
            scored.append((-value, action))
            low = max(low, -value)
        if len(scored) < len(ranked):
            # The best move of the last full round was tried first, so a partial
            # round is still at least as good.
            if scored:
                submit(max(scored, key=lambda pair: pair[0])[1])
            break
        ranked = sorted(scored, key=lambda pair: -pair[0])
        submit(ranked[0][1])
    return None
