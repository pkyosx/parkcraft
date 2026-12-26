# id: football-rush
# name: 猛攻隊
# game: football
# style: 全員進攻，一有機會就射門，連守門員都會衝到中場

GOAL = 2800

def far(a, x, y):
    return abs(a["x"] - x) + abs(a["y"] - y)

def clamp(n, limit):
    return max(-limit, min(limit, n))

def play(view):
    state = view["state"]
    ball, mine, theirs = state["ball"], state["mine"], state["theirs"]
    ours = any([p["has_ball"] for p in mine])
    ahead = 4 if ball["free"] else 2
    bx = clamp(ball["x"] + ahead * ball["vx"], 2750)
    by = clamp(ball["y"] + ahead * ball["vy"], 1750)
    chasers = sorted(mine[1:], key=lambda p: far(p, bx, by) + 60 * p["down"])
    hunters = [p["number"] for p in chasers[:2]]
    lanes = {2: -900, 3: 900, 4: -350, 5: 350}
    orders = []
    for p in mine:
        n = p["number"]
        if p["has_ball"]:
            if n == 1 and p["x"] < -1000:
                front = max(mine[1:], key=lambda q: q["x"])
                orders.append(["lob", clamp(front["x"] + 300, 2000), front["y"]])
            elif p["x"] > 1500 and abs(p["y"]) < 1300:
                keeper = theirs[0]
                orders.append(["shoot", -250 if keeper["y"] > 0 else 250])
            else:
                orders.append(["sprint", 2300, p["y"] // 3])
        elif n == 1:
            if ours and ball["x"] > 600:
                orders.append(["sprint", 1500, by // 4])
            elif ball["flying"] and p["x"] > -1800:
                # Too busy admiring the ball to run home.
                orders.append(["stay"])
            else:
                orders.append(["sprint" if ball["x"] < 0 else "run", -2620, clamp(by // 4, 300)])
        elif ball["free"] and ball["x"] > 1700 and n == hunters[0]:
            orders.append(["shoot", 0])
        elif not ours and n in hunters:
            if not ball["free"] and far(p, ball["x"], ball["y"]) < 250 and view["seed"] % 3 == 0:
                orders.append(["tackle"])
            else:
                orders.append(["sprint", bx, by])
        elif ours:
            orders.append(["sprint" if p["stamina"] > 400 else "run", clamp(ball["x"] + 700, 2300), lanes[n]])
        else:
            orders.append(["sprint" if p["x"] > ball["x"] else "run", clamp(ball["x"] - 900, 2400), lanes[n] // 2 + by // 3])
    return {"type": "orders", "orders": orders}
