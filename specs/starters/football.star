# 足球的入門範例：改上面這幾個數字，踢法就會不一樣。

CHASERS = 2        # 幾個人去追球，1 到 4。多一點搶得到球，但後面會沒人
SHOOT_FROM = 1300  # 帶球到 x 多少才射門，對手的球門在 2800。越小越早射，也越容易射偏
SUPPORT = 700      # 隊友拿球時，其他人跑到球前面多遠
RETREAT = 900      # 對手拿球時，沒去追的人退到球後面多遠。越大越保守
KEEPER = 250       # 守門員最多離球門中央多遠

# 沒去追球的人各自守哪一條線（y），邊線在 -1800 和 1800
LANES = {2: -900, 3: 900, 4: -400, 5: 400}

def clamp(n, limit):
    return max(-limit, min(limit, n))

def play(view):
    state = view["state"]
    ball, mine, theirs = state["ball"], state["mine"], state["theirs"]
    ours = any([p["has_ball"] for p in mine])

    # 球再過 0.3 秒會到哪裡
    bx = clamp(ball["x"] + 3 * ball["vx"], 2700)
    by = clamp(ball["y"] + 3 * ball["vy"], 1700)

    # 離球最近的幾個人去追，守門員不算
    near = sorted(mine[1:], key=lambda p: abs(p["x"] - bx) + abs(p["y"] - by))
    chasers = [p["number"] for p in near[:CHASERS]]

    orders = []
    for p in mine:
        n = p["number"]
        if p["has_ball"] and n == 1:
            # 守門員拿到球：踢高球給跑最前面的隊友
            front = max(mine[1:], key=lambda q: q["x"])
            orders.append(["lob", clamp(front["x"], 2500), front["y"]])
        elif p["has_ball"] and p["x"] > SHOOT_FROM:
            # 射向守門員不在的那一邊
            orders.append(["shoot", -220 if theirs[0]["y"] > 0 else 220])
        elif p["has_ball"]:
            orders.append(["sprint", 2300, p["y"] // 2])
        elif n == 1:
            orders.append(["run", -2650, clamp(by // 4, KEEPER)])
        elif n in chasers and not ours:
            orders.append(["sprint", bx, by])
        elif ours:
            orders.append(["run", clamp(bx + SUPPORT, 2400), LANES[n]])
        else:
            orders.append(["run", clamp(bx - RETREAT, 2400), LANES[n]])
    return {"type": "orders", "orders": orders}
