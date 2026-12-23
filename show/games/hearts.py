TITLE = "傷心小棧"


def gap(event, step, scale):
    # a finished trick needs time to be gathered
    return step * (1.25 if (event["position"].get("trick") or {}).get("winner") else 0.7)
