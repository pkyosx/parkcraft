# id: board-strategist
# name: 布局派
# game: board
# style: 輪流替雙方往後推幾步，額度允許就越推越深；任何棋盤遊戲都能玩

STOPPED = -100000
RESERVE = 60000

def reach(at, steps, blocked, width, height):
    seen = {at: True}
    edge = [at]
    found = []
    for _ in range(steps):
        ahead = []
        for x, y in edge:
            for to in [(x + 1, y), (x, y + 1), (x - 1, y), (x, y - 1)]:
                if to in seen or to in blocked or to[0] < 1 or to[1] < 1 or to[0] > width or to[1] > height:
                    continue
                seen[to] = True
                ahead.append(to)
        found += ahead
        edge = ahead
    return found

def options(board, pieces, points, seat):
    blocked = dict(board["walls"])
    for piece in pieces:
        blocked[piece[2]] = True
    found = []
    for i, piece in enumerate(pieces):
        if piece[1] == seat:
            for to in reach(piece[2], piece[3], blocked, board["width"], board["height"]):
                found.append((points.get(to, 0), i, to))
    return sorted(found, key=lambda move: -move[0]) or [(0, -1, None)]

def after(pieces, points, move):
    gain, i, to = move
    if i < 0:
        return pieces, points
    piece = pieces[i]
    pieces = pieces[:i] + [(piece[0], piece[1], to, piece[3])] + pieces[i + 1:]
    if gain:
        points = {cell: value for cell, value in points.items() if cell != to}
    return pieces, points

def pull(pieces, points, seat):
    # Being close to valuable cells breaks ties when nothing can be taken in time.
    total = 0
    for cell, value in points.items():
        for piece in pieces:
            away = abs(piece[2][0] - cell[0]) + abs(piece[2][1] - cell[1])
            total += value * (12 - away) // piece[3] * (1 if piece[1] == seat else -1)
    return total

def search(board, pieces, points, seat, left, depth, low, high):
    if steps_left() < RESERVE:
        return STOPPED
    if left == 0 or not points:
        return 0
    if depth == 0:
        return pull(pieces, points, seat)
    for move in options(board, pieces, points, seat):
        gain = move[0] * 1000
        moved, rest = after(pieces, points, move)
        value = search(board, moved, rest, 3 - seat, left - 1, depth - 1, gain - high, gain - low)
        if value == STOPPED:
            return STOPPED
        low = max(low, gain - value)
        if low >= high:
            break
    return low

def play(view):
    legal = view["legal_actions"]
    if legal[0]["type"] == "pass":
        return legal[0]
    state = view["state"]
    board = {"width": state["width"], "height": state["height"], "walls": {(w["x"], w["y"]): True for w in state["walls"]}}
    pieces = [(p["id"], p["seat"], (p["x"], p["y"]), p["steps"]) for p in state["pieces"]]
    points = {(p["x"], p["y"]): p["value"] for p in state["points"]}
    seat, left = view["you"], state["turn_limit"] - view["turn"] + 1
    ranked = [(0, move) for move in options(board, pieces, points, seat)]
    for depth in range(left):
        scored = []
        low = -90000
        for _, move in ranked:
            moved, rest = after(pieces, points, move)
            gain = move[0] * 1000
            value = search(board, moved, rest, 3 - seat, left - 1, depth, gain - 90000, gain - low)
            if value == STOPPED:
                break
            scored.append((gain - value, move))
            low = max(low, gain - value)
        if len(scored) < len(ranked):
            break
        ranked = sorted(scored, key=lambda pair: -pair[0])
        _, i, to = ranked[0][1]
        submit({"type": "move", "piece": pieces[i][0], "x": to[0], "y": to[1]})
    return None
