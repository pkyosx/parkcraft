TITLE = "兩軍大戰"


def gap(event, step, scale):
    # the pauses of armies_table.go: picks go fast, crowded rounds stay longer
    return scale * (1.6 if not event.get("round") else 6.5 if len(event["round"]["popped"]) >= 4 else 5)
