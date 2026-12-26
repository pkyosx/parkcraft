import random, sys, threading
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import resident as body
from brain import TEMPERS, RandomBrain, Step, View
from resident import Answer, Resident

MAP = "入口島：起點。\n- 歡迎廣場：噴水池、椅子，2 人，你在這裡\n- 果汁吧：飲料攤，1 人\n搭船還可以到：黑白棋島（0 人醒著）、溫泉島（還沒開放）、雪人島（暫時休息，不能去）。\n還沒開放的雲島：遠遠一團白煙。"
LOOK = "你在入口島的歡迎廣場。水聲很輕。\n這裡有噴水池、椅子（還有 2 個位子）。\n你站著。\n這裡還有小浪（一隻貓）。"


class Clock:
    """Waiting takes no time, but is counted."""

    def __init__(self):
        self.now, self.stopped = 0.0, False

    def wait(self, seconds):
        self.now += seconds
        return self.stopped

    def is_set(self):
        return self.stopped


class Park:
    """Answers what it was told to, in turn; the last one again and again."""

    def __init__(self, clock, **answers):
        self.clock, self.answers, self.calls = clock, answers, []

    def call(self, tool, **given):
        self.calls.append((tool, given))
        if tool == "rest":
            self.clock.now += given["seconds"]
        said = self.answers.get(tool, ["好。"])
        said = said.pop(0) if len(said) > 1 else said[0]
        if isinstance(said, Exception):
            raise said
        if isinstance(said, dict):
            return Answer(True, said, "")
        return Answer(":" not in said, {"text": said}, said)


@pytest.fixture
def clock(monkeypatch):
    clock = Clock()
    monkeypatch.setattr(body.time, "monotonic", lambda: clock.now)
    return clock


def resident(clock, brain=None, **answers):
    notes = []
    one = Resident(Park(clock, **answers), brain, clock, lambda **what: notes.append(what))
    one.notes = notes
    return one


class TestResident:
    def test_see_finds_the_things_here(self, clock):
        one = resident(clock, look=[{"place": "gate/plaza", "text": LOOK, "actions_left": 7}])
        one.see()
        assert (one.view.place, one.view.things, one.view.actions_left) == ("gate/plaza", ["噴水池", "椅子"], 7)

    def test_read_map_offers_other_places_and_open_islands(self, clock):
        one = resident(clock, see_map=[MAP])
        one.read_map()
        assert one.view.places == {"果汁吧": ["飲料攤", "1 人"]}
        assert one.view.islands == ["黑白棋島"]

    def test_walk_waits_until_it_is_there(self, clock):
        one = resident(clock, go_to=["大約 14 秒後到。"], look=[{"place": "gate/plaza", "text": "你正走去果汁吧，5 秒後到。"}, {"place": "gate/juice", "text": "到了"}])
        assert one.walk("果汁吧").ok
        assert one.view.place == "gate/juice" and clock.now == 21

    @pytest.mark.parametrize("trouble", ["park_full: 客滿了", OSError("refused")])
    def test_call_tries_again_when_the_park_is_full_or_away(self, clock, trouble):
        assert resident(clock, use=[trouble] * 100 + ["拿到了"]).call("use", thing="飲料攤").ok
        assert clock.now > 0

    def test_do_tells_the_brain_why_it_failed(self, clock):
        assert resident(clock, go_to=["cell_full: 擠不下"]).do(Step("go", "果汁吧")).code == "cell_full"

    def test_call_keeps_asking_while_test_residents_are_unwanted(self, clock):
        assert resident(clock, look=["testers_away: 先離開"] * 100 + ["好"]).call("look").ok
        assert clock.now == 100 * body.AWAY

    def test_live_says_goodbye_when_stopped(self, clock):
        class Brain:
            def next(self, view):
                clock.stopped = True
                return Step("sit", stay=60)

        one = resident(clock, Brain(), look=[{"place": "gate/plaza", "text": LOOK}], see_map=[MAP])
        one.live()
        assert one.door.calls[-1][0] == "leave"


class TestRandomBrain:
    @pytest.mark.parametrize("temper", TEMPERS)
    def test_next_only_chooses_what_is_there(self, temper):
        brain = RandomBrain(temper, random.Random(1))
        view = View(place="gate/plaza", things=["椅子", "望遠鏡", "飲料攤"], places={"果汁吧": ["飲料攤"]}, islands=["黑白棋島"])
        for _ in range(300):
            step = brain.next(view)
            assert step.what in {"go": ["果汁吧", "黑白棋島"], "use": ["飲料攤"], "sit": [""], "home": [""]}[step.do]

    def test_next_goes_home_when_no_actions_are_left(self):
        assert RandomBrain("到處跑", random.Random(1)).next(View(actions_left=0)).do == "home"
