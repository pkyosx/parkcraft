TITLE = "黑白棋"


def gap(event, step, scale):
    # the pace of kinds.go: fast at first, slow for the last five squares
    discs = sum(event["position"]["scores"])
    return step / 1.5 * (0.6 if event.get("opening") else 1 if discs <= 24 else 2.5 if discs >= 59 else 1.5)
