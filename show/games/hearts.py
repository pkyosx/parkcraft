TITLE = "傷心小棧"


def gap(event, step, scale):
    # the pace of kinds.go: all four pass at once, plain cards go fast until hearts are broken, a finished trick is gathered
    position = event["position"]
    if position["phase"] == "passing":
        return step * bool((position.get("trick") or {}).get("winner"))
    fast = event["action"] == "play" and not position["hearts_broken"]
    return step * 0.665 * ((1 if fast else 2) + bool((position.get("trick") or {}).get("winner")))
