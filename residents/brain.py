"""What a resident does next. This is the only part that a model replaces later.

A brain has one method:

    next(view) -> Step

It is asked whenever the last step is done. It never talks to the park, and it need not
know about walking times, queues or errors: the body in resident.py takes care of them.
"""
from dataclasses import dataclass, field


@dataclass
class View:
    """What a resident knows. Everything comes from the answers of the park."""
    place: str = ""                               # such as gate/plaza
    text: str = ""                                # what look says
    things: list = field(default_factory=list)    # what can be used here
    places: dict = field(default_factory=dict)    # name of a place on this island -> things there
    islands: list = field(default_factory=list)   # names of the islands a boat goes to
    actions_left: int = 100
    happened: list = field(default_factory=list)  # what went on around since the last step
    last: str = ""                                # what came of the last step, or why it failed


@dataclass
class Step:
    """do is one of: go (to a place or an island), use (a stall here), sit and home (leave the
    park). stay is how many seconds to remain there afterwards; after
    home it is how long to stay away."""
    do: str
    what: str = ""
    stay: float = 0


# How likely each resident is to do what, and how long it takes over it.
TEMPERS = {
    "愛坐著": dict(go=6, sit=4, use=2, boat=1, home=.1, pace=1.2),
    "到處跑": dict(go=10, sit=1, use=1, boat=3, home=.1, pace=.5),
    "貪吃": dict(go=7, sit=1, use=4, boat=1, home=.1, pace=.8),
    "愛坐船": dict(go=5, sit=1, use=1, boat=6, home=.1, pace=.6),
}
TREATS = ("飲料攤", "爆米花攤")


class RandomBrain:
    """Chance, coloured by a temper."""

    def __init__(self, temper, rng):
        self.t, self.rng = TEMPERS[temper], rng

    def next(self, view):
        t, rng = self.t, self.rng
        if view.actions_left <= 0:
            return Step("home", stay=rng.uniform(1800, 2100))
        stalls = [x for x in view.things if x in TREATS]
        chances = {"go": t["go"] if view.places else 0, "sit": t["sit"], "use": t["use"] if stalls else 0, "boat": t["boat"] if view.islands else 0, "home": t["home"]}
        if view.last.startswith("cell_full") or view.last.startswith("no_path"):
            chances["go"] += 5
        choice = rng.choices(list(chances), chances.values())[0]
        stay = rng.uniform(10, 40) * t["pace"]
        if choice == "go":
            likes = [p for p, things in view.places.items() if set(things) & set(TREATS)] if t["use"] > 5 and rng.random() < .5 else []
            return Step("go", rng.choice(likes or list(view.places)), stay)
        if choice == "use":
            return Step("use", rng.choice(stalls), stay)
        if choice == "boat":
            return Step("go", rng.choice(view.islands), stay)
        if choice == "home":
            return Step("home", stay=rng.uniform(60, 300))
        return Step("sit", stay=stay * 2)
