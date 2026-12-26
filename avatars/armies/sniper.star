# id: armies-sniper
# name: 遠打隊
# game: armies
# style: 河豚擋在前面，水槍蝦躲在後面，從三格外專打最虛弱的對手

def pick(view):
    can = [action["kind"] for action in view["legal_actions"]]
    first = view["state"]["coins"][view["you"] - 1] == 10
    for kind in ["puffer", "shrimp", "star", "flyfish"] if first else ["shrimp", "star", "puffer", "flyfish"]:
        if kind in can:
            return {"type": "pick", "kind": kind}

def play(view):
    if view["phase"] == "pick":
        return pick(view)
    state = view["state"]
    you, team = view["you"], state["team"]
    ability = {k["id"]: k for k in state["kinds"]}
    foes, others, mine = [], {}, {}
    for u in state["units"]:
        if u["seat"] == you:
            mine[u["unit"]] = u
            continue
        others[(u["x"], u["y"])] = True
        if (u["seat"] - 1) // 5 + 1 != team:
            k = ability[u["kind"]]
            foes.append((u["x"], u["y"], u["hp"], k["power"], k["move"] + k["range"]))
    row = 3 * ((you - 1) % 5) + 2
    flag = min(state["flags"], key=lambda f: abs(f["y"] - row) + (4 if f["holder"] == team else 0))
    orders, taken = [], {}
    for r in state["reach"]:
        u = mine[r["unit"]]
        kind = ability[u["kind"]]
        best, value = None, -1000000
        for x, y in r["cells"]:
            if (x, y) in taken:
                continue
            danger, weakest, near = 0, 99, 99
            for fx, fy, hp, power, threat in foes:
                far = abs(fx - x) + abs(fy - y)
                if far <= threat:
                    danger += power
                if far <= kind["range"] and hp < weakest:
                    weakest = hp
                if far < near:
                    near = far
            score = -3 * max(0, abs(flag["x"] - x) + abs(flag["y"] - y) - 1) - danger
            if kind["heal"] == 0 and weakest < 99:
                score += 26 - weakest
            if abs(flag["x"] - x) <= 1 and abs(flag["y"] - y) <= 1:
                score += 12
            if near < kind["range"]:
                score -= 2 * (kind["range"] - near)
            if (x, y) in others:
                score -= 40
            if score > value:
                best, value = (x, y), score
        if best != None:
            taken[best] = True
            orders.append({"unit": r["unit"], "x": best[0], "y": best[1]})
    return {"type": "move", "orders": orders}
