# id: armies-guard
# name: 守旗隊
# game: armies
# style: 河豚站在旗子上，海星在後面補體力，用暗號告訴隊友自己守哪一支旗

def pick(view):
    can = [action["kind"] for action in view["legal_actions"]]
    state = view["state"]
    first = state["coins"][view["you"] - 1] == 10
    for kind in ["puffer", "star", "flyfish"] if first else ["star", "puffer", "flyfish"]:
        if kind in can:
            return {"type": "pick", "kind": kind}

# Signals 1, 2 and 3 name the flag a captain looks after.
def post(view):
    state = view["state"]
    place = (view["you"] - 1) % 5
    heard = state["signals"]
    if 1 <= heard[place] and heard[place] <= 3:
        return heard[place] - 1
    rows = [abs(f["y"] - (3 * place + 2)) for f in state["flags"]]
    watched = [0, 0, 0]
    for i, signal in enumerate(heard):
        if i != place and 1 <= signal and signal <= 3:
            watched[signal - 1] += 1
    return min(range(3), key=lambda i: rows[i] + 4 * watched[i])

def play(view):
    if view["phase"] == "pick":
        return pick(view)
    state = view["state"]
    you, team = view["you"], state["team"]
    ability = {k["id"]: k for k in state["kinds"]}
    goal = post(view)
    flag = state["flags"][goal]
    foes, others, mine = [], {}, {}
    for u in state["units"]:
        if u["seat"] == you:
            mine[u["unit"]] = u
            continue
        others[(u["x"], u["y"])] = True
        if (u["seat"] - 1) // 5 + 1 != team:
            foes.append((u["x"], u["y"]))
    home = -1 if team == 1 else 1
    orders, taken = [], {}
    for r in state["reach"]:
        u = mine[r["unit"]]
        kind = ability[u["kind"]]
        healer = kind["heal"] > 0
        aim = (flag["x"] + 2 * home, flag["y"]) if healer else (flag["x"], flag["y"])
        best, value = None, -1000000
        for x, y in r["cells"]:
            if (x, y) in taken:
                continue
            score = -6 * (abs(aim[0] - x) + abs(aim[1] - y))
            if not healer and abs(flag["x"] - x) <= 1 and abs(flag["y"] - y) <= 1:
                score += 12
            near = min([abs(fx - x) + abs(fy - y) for fx, fy in foes])
            if healer and near <= 2:
                score -= 15
            if not healer and near <= 1:
                score += 8
            if (x, y) in others:
                score -= 40
            if score > value:
                best, value = (x, y), score
        if best != None:
            taken[best] = True
            orders.append({"unit": r["unit"], "x": best[0], "y": best[1]})
    return {"type": "move", "orders": orders, "signal": goal + 1}
