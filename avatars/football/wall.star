# id: football-wall
# name: 鐵桶陣
# game: football
# style: 四個人縮在自己門前，搶到球就一腳長傳給前面唯一的前鋒

def far(a, x, y):
    return abs(a["x"] - x) + abs(a["y"] - y)

def clamp(n, limit):
    return max(-limit, min(limit, n))

def play(view):
    state = view["state"]
    ball, mine, theirs = state["ball"], state["mine"], state["theirs"]
    ours = any([p["has_ball"] for p in mine])
    bx = clamp(ball["x"] + 3 * ball["vx"], 2750)
    by = clamp(ball["y"] + 3 * ball["vy"], 1750)
    near = min(mine[1:], key=lambda p: far(p, bx, by) + 60 * p["down"])["number"]
    posts = {2: -500, 3: 500, 4: 0}
    orders = []
    for p in mine:
        n = p["number"]
        if p["has_ball"]:
            if theirs[0]["x"] < 1600:
                # Their keeper is out for a walk.
                orders.append(["lob", 2300, 0] if p["x"] < 500 else ["shoot", 0])
            elif n == 5 or p["x"] > 800:
                if p["x"] > 1700 and abs(p["y"]) < 1200:
                    orders.append(["shoot", -260 if theirs[0]["y"] > 0 else 260])
                else:
                    orders.append(["sprint", 2400, p["y"] // 2])
            else:
                striker = mine[4]
                orders.append(["lob", clamp(striker["x"] + 500, 2100), clamp(striker["y"], 1200)])
        elif n == 1:
            orders.append(["run", -2640, clamp(by // 5, 280)])
        elif n == 5:
            if ball["free"] and ball["x"] > 0 or n == near and ball["x"] > -300:
                orders.append(["sprint", bx, by])
            else:
                orders.append(["run", 900, 500 if by < 0 else -500])
        elif n == near and ball["x"] < 300:
            if not ours and not ball["free"] and far(p, ball["x"], ball["y"]) < 260 and view["seed"] % 4 == 0:
                orders.append(["tackle"])
            else:
                orders.append(["sprint", bx, by])
        else:
            # Between the ball and the goal, a little apart from each other.
            line = clamp(-1900 + (ball["x"] + 2800) // 8, 2700)
            orders.append(["run", line, clamp(posts[n] + by // 3, 1500)])
    return {"type": "orders", "orders": orders}
