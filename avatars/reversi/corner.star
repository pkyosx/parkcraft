# id: reversi-corner
# name: 角落派
# game: reversi
# style: 只看位置：搶角落、避開角落斜對面、偏好邊線

CORNERS = [(1, 1), (8, 1), (1, 8), (8, 8)]
NEAR_CORNERS = [(2, 2), (7, 2), (2, 7), (7, 7)]

def value(action):
    if action["type"] == "pass":
        return 0
    spot = (action["x"], action["y"])
    if spot in CORNERS:
        return 100
    if spot in NEAR_CORNERS:
        return -50
    if action["x"] in (1, 8) or action["y"] in (1, 8):
        return 10
    return 0

def play(view):
    return max(view["legal_actions"], key=value)
