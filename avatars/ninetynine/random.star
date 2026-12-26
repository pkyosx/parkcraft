# id: ninetynine-random
# name: 隨機組
# game: ninetynine
# style: 從合法動作中隨機選，作為對照組

def play(view):
    return view["legal_actions"][view["seed"] % len(view["legal_actions"])]
