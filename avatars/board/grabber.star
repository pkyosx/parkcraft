# id: board-grabber
# name: 搶分派
# game: board
# style: 眼前有分就拿最多的，沒有就走向最近的得分格；任何棋盤遊戲都能玩

def play(view):
    points = view["state"]["points"]
    best, choice = None, None
    for action in view["legal_actions"]:
        if action["type"] == "pass":
            return action
        gain = max([p["value"] for p in points if p["x"] == action["x"] and p["y"] == action["y"]] + [0])
        near = min([abs(p["x"] - action["x"]) + abs(p["y"] - action["y"]) for p in points])
        rank = (gain, -near)
        if best == None or rank > best:
            best, choice = rank, action
    return choice
