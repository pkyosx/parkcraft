# id: reversi-random
# name: 隨機組
# game: reversi
# style: 從合法動作中隨機選，作為對照組

def play(view):
    legal = view["legal_actions"]
    return legal[view["seed"] % len(legal)]
