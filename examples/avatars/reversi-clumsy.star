# id: reversi-clumsy
# name: 迷糊章魚
# game: reversi
# author: author
# style: 示範用：輪流示範被退回、超出上限與出錯

def play(view):
    legal = view["legal_actions"]
    kind = view["turn"] // 2 % 8
    if kind == 1 and not view["rejected"]:
        submit({"type": "place", "x": 1, "y": 9})
        submit("d3")
        return {"type": "place", "x": 4, "y": 4}
    if kind == 2:
        submit(legal[0])
        while True:
            pass
    if kind == 3:
        while True:
            pass
    if kind == 4:
        submit(legal[0])
        submit(legal[-1])
        return [0] * 20000000
    if kind == 5:
        return "x" * 200000000
    if kind == 6:
        submit(legal[0])
        return view["no_such_field"]
    if kind == 7:
        return legal[len(legal)]
    return legal[0]
