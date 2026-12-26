TITLE = "足球"


def gap(event, step, scale):
    # half a second a step, and what the server adds; the pictures inside a step have a pace of their own
    kinds = {i["type"] for i in event.get("incidents", [])}
    extra = 9 if kinds & {"goal", "own_goal", "empty_goal"} else 4.5 if "half_time" in kinds else 1.8 if "whiff" in kinds else 0
    return 0.5 + extra
