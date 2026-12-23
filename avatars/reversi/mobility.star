# id: reversi-mobility
# name: 限制派
# game: reversi
# style: 看一步之後：讓對手能下的位置最少，並守住角落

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

def play(view):
    legal = view["legal_actions"]
    if legal[0]["type"] == "pass":
        return legal[0]
    own, opp = read(view)

    def value(action):
        disc = bit_of(action)
        turned = flips(own, opp, disc)
        after, left = own | disc | turned, opp ^ turned
        replies = moves(left, after)
        score = -10 * count(replies) - count(turned)
        if disc & CORNERS:
            score += 300
        if replies & CORNERS:
            score -= 200
        return score

    return max(legal, key=value)
