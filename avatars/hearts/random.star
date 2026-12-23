# id: hearts-random
# name: 隨機組
# game: hearts
# style: 從合法動作中隨機選，作為對照組

def play(view):
    seed = view["seed"]
    action = view["legal_actions"][seed % len(view["legal_actions"])]
    if action["type"] == "play":
        return action
    cards = list(action["from"])
    chosen = []
    for _ in range(action["choose"]):
        chosen.append(cards.pop(seed % len(cards)))
        seed = (seed * 1103515245 + 12345) % (1 << 31)
    return {"type": "pass", "cards": chosen}
