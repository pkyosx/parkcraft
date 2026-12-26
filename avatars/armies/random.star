# id: armies-random
# name: 亂走隊
# game: armies
# style: 隨便選、隨便走，用來當比較的基準

def play(view):
    seed = view["seed"]
    if view["phase"] == "pick":
        legal = view["legal_actions"]
        return legal[seed % len(legal)]
    orders = []
    for r in view["state"]["reach"]:
        seed = (seed * 48271 + 11) % 2147483647
        x, y = r["cells"][seed % len(r["cells"])]
        orders.append({"unit": r["unit"], "x": x, "y": y})
    return {"type": "move", "orders": orders}
