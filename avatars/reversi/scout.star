# id: reversi-scout
# name: 情報派
# game: reversi
# style: 認出對手是誰，照對手已知的習慣預測下一手；不認識的對手就當成會選最不利於自己的一手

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

EDGE = FULL ^ (INNER & 0x00ffffffffffff00)
NEAR = RISKY[0][0] | RISKY[1][0] | RISKY[2][0] | RISKY[3][0]

def judge(own, opp):
    score = 8 * (count(moves(own, opp)) - count(moves(opp, own)))
    return score + 60 * (count(own & CORNERS) - count(opp & CORNERS))

# How known opponents choose. Squares are tried from the top left, as they are
# listed in legal_actions, and the first best one wins.
def like_corner(own, opp, disc):
    if disc & CORNERS:
        return 100
    if disc & NEAR:
        return -50
    return 10 if disc & EDGE else 0

def like_mobility(own, opp, disc):
    turned = flips(own, opp, disc)
    after, left = own | disc | turned, opp ^ turned
    replies = moves(left, after)
    score = -10 * count(replies) - count(turned)
    if disc & CORNERS:
        score += 300
    if replies & CORNERS:
        score -= 200
    return score

HABITS = {"reversi-corner": like_corner, "reversi-mobility": like_mobility}

def after_reply(own, opp, disc):
    turned = flips(opp, own, disc)
    return judge(own ^ turned, opp | disc | turned)

def play(view):
    legal = view["legal_actions"]
    if len(legal) == 1:
        return legal[0]
    own, opp = read(view)
    rival = [player["id"] for player in view["players"] if player["seat"] != view["you"]][0]
    habit = HABITS.get(rival)
    best, choice = None, None
    for action in legal:
        disc = bit_of(action)
        turned = flips(own, opp, disc)
        after, left = own | disc | turned, opp ^ turned
        replies = squares(moves(left, after))
        if not replies:
            value = judge(after, left) + 40
        elif rival == "reversi-random":
            value = sum([after_reply(after, left, reply) for reply in replies]) // len(replies)
        elif habit:
            value = after_reply(after, left, max(replies, key=lambda reply: habit(left, after, reply)))
        else:
            value = min([after_reply(after, left, reply) for reply in replies])
        if best == None or value > best:
            best, choice = value, action
            submit(choice)
    return choice

def sum(values):
    total = 0
    for value in values:
        total += value
    return total
