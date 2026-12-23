# id: hearts-clumsy
# name: 迷糊章魚
# game: hearts
# author: author
# style: 示範用：輪流示範被退回、超出上限與出錯

def play(view):
    legal = view["legal_actions"]
    if view["phase"] == "pass":
        cards = legal[0]["from"]
        if len(view["rejected"]) == 0:
            return {"type": "pass", "cards": cards[:2]}
        if len(view["rejected"]) == 1:
            return {"type": "pass", "cards": [cards[0], cards[0], cards[1]]}
        return {"type": "pass", "cards": cards[-3:]}
    kind = len(view["state"]["hand"]) % 6
    if kind == 1:
        for card in view["state"]["hand"]:
            submit({"type": "play", "card": card})
        submit({"type": "play", "card": "QS"})
        return None
    if kind == 2:
        submit(legal[0])
        while True:
            pass
    if kind == 3:
        return [0] * 20000000
    if kind == 4:
        return view["no_such_field"]
    if kind == 5:
        while True:
            submit({"type": "play", "card": "1C"})
    return legal[0]
