# id: football-passer
# name: 傳傳樂
# game: football
# style: 有人靠近就傳給最空的隊友，非得傳到門前才肯射

def far(a, x, y):
    return abs(a["x"] - x) + abs(a["y"] - y)

def clamp(n, limit):
    return max(-limit, min(limit, n))

def space(p, others):
    return min([far(q, p["x"], p["y"]) for q in others if q["down"] < 5] + [9000])

def blocked(a, b, others):
    # An opponent close to the line between two players spoils the pass.
    dx, dy = b["x"] - a["x"], b["y"] - a["y"]
    size = dx * dx + dy * dy + 1
    for q in others:
        ex, ey = q["x"] - a["x"], q["y"] - a["y"]
        along = ex * dx + ey * dy
        if along > 0 and along < size:
            off = ex * dy - ey * dx
            if off * off < 170 * 170 * size:
                return True
    return False

def play(view):
    state = view["state"]
    ball, mine, theirs = state["ball"], state["mine"], state["theirs"]
    ours = any([p["has_ball"] for p in mine])
    ahead = 4 if ball["free"] else 2
    bx = clamp(ball["x"] + ahead * ball["vx"], 2750)
    by = clamp(ball["y"] + ahead * ball["vy"], 1750)
    order = sorted(mine[1:], key=lambda p: far(p, bx, by) + 60 * p["down"])
    near, second = order[0]["number"], order[1]["number"]
    spots = {2: (-700, -900), 3: (-700, 900), 4: (650, -800), 5: (650, 800)}
    orders = []
    for p in mine:
        n = p["number"]
        if p["has_ball"]:
            best, value = None, -9000
            for q in mine[1:]:
                if q["number"] != n and q["down"] == 0 and not blocked(p, q, theirs):
                    v = min(space(q, theirs), 900) + q["x"] // 2
                    if v > value:
                        best, value = q, v
            alone = space(p, theirs)
            goal = {"x": 2800, "y": 0}
            if p["x"] > 1600 and abs(p["y"]) < 1100 or p["x"] > 1100 and not blocked(p, goal, theirs[1:]):
                orders.append(["shoot", -270 if theirs[0]["y"] > 0 else 270])
            elif best and (alone < 420 or n == 1 or best["x"] > p["x"] + 500):
                orders.append(["pass", best["number"]])
            elif n == 1:
                orders.append(["lob", 0, 1000 if view["seed"] % 2 else -1000])
            else:
                orders.append(["run", 2300, p["y"] // 2])
        elif n == 1:
            orders.append(["run", -2620, clamp(by // 4, 300)])
        elif n == near and not ours:
            orders.append(["sprint", bx, by])
        elif n == second and not ours and ball["x"] < 600:
            # The second one waits between the ball and the goal.
            orders.append(["sprint", clamp(bx - 350, 2700), by * 3 // 4])
        else:
            x, y = spots[n]
            shift = ball["x"] * 3 // 4 + (350 if ours else -350)
            orders.append(["run", clamp(x + shift, 2350), clamp(y + by // 5, 1600)])
    return {"type": "orders", "orders": orders}
