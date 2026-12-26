TITLE = "九九"


def gap(event, step, scale):
    # somebody out needs time to be laughed at, and a high count time to be feared
    return step * (3.8 if event["action"] == "out" else 2.5 if event["position"]["total"] >= 80 else 1.8) / 1.8
