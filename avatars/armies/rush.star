# id: armies-rush
# name: 衝鋒隊
# game: armies
# style: 先搶鯊魚，對手快守不住旗子時，專挑最虛弱的那個咬

WANTED = ["shark", "puffer", "flyfish", "shrimp", "star"]

def pick(view):
    can = [action["kind"] for action in view["legal_actions"]]
    for kind in WANTED:
        if kind in can:
            return {"type": "pick", "kind": kind}

def play(view):
    if view["phase"] == "pick":
        return pick(view)
    state = view["state"]
    you, team = view["you"], state["team"]
    ability = {k["id"]: k for k in state["kinds"]}
    foes, friends, mine = [], {}, {}
    for u in state["units"]:
        if (u["seat"] - 1) // 5 + 1 != team:
            foes.append((u["x"], u["y"], u["hp"]))
        elif u["seat"] == you:
            mine[u["unit"]] = u
        else:
            friends[(u["x"], u["y"])] = True
    row = 3 * ((you - 1) % 5) + 2
    flag = min(state["flags"], key=lambda f: abs(f["y"] - row) + (6 if f["holder"] == team else 0))
    foe_at = {(x, y): True for x, y, hp in foes}
    orders, taken = [], {}
    for r in state["reach"]:
        u = mine[r["unit"]]
        kind = ability[u["kind"]]
        # The prey is weak, near and close to the flag we want.
        prey = min(foes, key=lambda f: 2 * (abs(f[0] - u["x"]) + abs(f[1] - u["y"])) + 2 * (abs(f[0] - flag["x"]) + abs(f[1] - flag["y"])) + f[2])
        best, value = None, -1000000
        for x, y in r["cells"]:
            if (x, y) in taken:
                continue
            far = abs(prey[0] - x) + abs(prey[1] - y)
            score = -4 * max(0, far - kind["range"]) - 3 * (abs(flag["x"] - x) + abs(flag["y"] - y))
            if far <= kind["range"]:
                score += 10
            for f in state["flags"]:
                if abs(f["x"] - x) <= 1 and abs(f["y"] - y) <= 1:
                    score += 10
            if (x, y) in friends:
                score -= 40
            if (x, y) in foe_at:
                score -= 50
            if score > value:
                best, value = (x, y), score
        if best != None:
            taken[best] = True
            orders.append({"unit": r["unit"], "x": best[0], "y": best[1]})
    return {"type": "move", "orders": orders}
