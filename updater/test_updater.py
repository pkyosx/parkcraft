"""python3 -m unittest updater/test_updater.py   A small script stands in for `octopark`; nothing is installed."""
import contextlib
import importlib.machinery
import importlib.util
import io
import json
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.dont_write_bytecode = True
loader = importlib.machinery.SourceFileLoader("octopark_auto_update", str(Path(__file__).resolve().parent / "octopark-auto-update"))
updater = importlib.util.module_from_spec(importlib.util.spec_from_loader("octopark_auto_update", loader))
loader.exec_module(updater)

# It reads what to answer from park.json, and keeps what it was asked in asked.
FAKE = """#!{python}
import json, pathlib, sys
folder = pathlib.Path({folder!r})
park = json.loads((folder / "park.json").read_text())
words = sys.argv[1:]
with open(folder / "asked", "a") as file:
    file.write(" ".join(words) + "\\n")
if words[0] == "status":
    print(json.dumps({{"version": park["current"], "last_update": park["last"]}}))
elif "--check" in words:
    code = park["check"] if park["check"] is not None else 0 if park["latest"] == park["current"] else 10
    if code in (0, 10):
        print(json.dumps({{"current": park["current"], "latest": park["latest"], "available": code == 10}}))
    sys.exit(code)
else:
    park["during"] = json.loads(pathlib.Path({state!r}).read_text())["skipped"]
    version = park["really"] or park["latest"]
    if park["update"] == 0:
        park["current"] = version
    if park["remembers"]:
        park["last"] = {{"at": str(len((folder / "asked").read_text())), "code": park["update"], "version": version}}
    (folder / "park.json").write_text(json.dumps(park))
    sys.exit(park["update"])
"""


class Updates(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = Path(folder.name)
        state = self.folder / "state" / "state.json"
        fake = self.folder / "octopark"
        fake.write_text(FAKE.format(python=sys.executable, folder=str(self.folder), state=str(state)))
        fake.chmod(0o755)
        (self.folder / "asked").touch()
        self.now = 1_000_000.0
        for change in (mock.patch.object(updater, "OCTOPARK", str(fake)), mock.patch.object(updater, "STATE", state),
                       mock.patch.object(updater.time, "time", lambda: self.now), mock.patch.object(updater, "is_on", lambda: True)):
            change.start()
            self.addCleanup(change.stop)
        self.park(current="v1.0", latest="v1.0", check=None, update=0, really=None, remembers=True, last=None)

    def park(self, **changes):
        path = self.folder / "park.json"
        now = (json.loads(path.read_text()) if path.exists() else {}) | changes
        path.write_text(json.dumps(now))
        return now

    def asked(self):
        """What was asked for since the last time, without the reading of the status."""
        path = self.folder / "asked"
        lines = [line for line in path.read_text().splitlines() if not line.startswith("status")]
        path.write_text("")
        return lines

    def run_once(self, *words):
        with contextlib.redirect_stdout(io.StringIO()) as said:
            self.assertEqual(updater.main(["run", *words]), 0)
        self.said = said.getvalue()
        return self.asked()

    def hour(self):
        self.now += updater.HOUR

    def shown(self):
        with contextlib.redirect_stdout(io.StringIO()) as said:
            updater.main(["status", "--json"])
        return json.loads(said.getvalue())

    CHECK, UPDATE = "update --check --json", "update"

    def test_nothing_new(self):
        self.assertEqual(self.run_once(), [self.CHECK])
        self.assertEqual(self.shown()["code"], 0)
        self.now += updater.HOUR - 1
        self.assertEqual(self.run_once(), [])
        self.now += 1
        self.assertEqual(self.run_once(), [self.CHECK])

    def test_new_version(self):
        self.park(latest="v1.1")
        self.assertEqual(self.run_once(), [self.CHECK, self.UPDATE])
        self.assertEqual(self.park()["current"], "v1.1")
        self.assertIsNone(self.shown()["skipped"])
        self.hour()
        self.assertEqual(self.run_once(), [self.CHECK])

    def test_source_is_passed_on(self):
        self.park(latest="v1.1")
        self.assertEqual(self.run_once("--from", "/a folder"), [self.CHECK + " --from /a folder", self.UPDATE + " --from /a folder"])

    def test_failed_version_is_left_alone(self):
        for code, remembers in ((1, False), (1, True), (21, True), (22, True), (23, True), (24, True)):
            with self.subTest(code=code, remembers=remembers):
                self.park(current="v1.0", latest="v1.1", update=code, remembers=remembers, last=None)
                self.assertEqual(self.run_once(), [self.CHECK, self.UPDATE])
                self.assertIn("v1.1", self.said)
                self.assertEqual(self.shown()["skipped"], {"version": "v1.1", "code": code})
                for _ in range(3):
                    self.hour()
                    self.assertEqual(self.run_once(), [self.CHECK])
                self.assertEqual(self.said, "")
                self.park(latest="v1.2", update=0, remembers=True)
                self.hour()
                self.assertEqual(self.run_once(), [self.CHECK, self.UPDATE])
                self.assertIsNone(self.shown()["skipped"])
                self.hour()

    def test_failed_version_is_the_one_that_was_tried(self):
        self.park(latest="v1.1", really="v1.2", update=23)
        self.run_once()
        self.assertEqual(self.shown()["skipped"]["version"], "v1.2")

    def test_failure_by_hand_counts(self):
        self.park(latest="v1.1", last={"at": "then", "code": 23, "version": "v1.1"})
        self.assertEqual(self.run_once(), [self.CHECK])
        self.assertEqual(self.shown()["skipped"], {"version": "v1.1", "code": 23})
        self.park(last={"at": "later", "code": 20, "version": "v1.1"})
        self.hour()
        self.assertEqual(self.run_once(), [self.CHECK])

    def test_owner_has_gone_back(self):
        self.park(latest="v1.1")
        self.run_once()
        self.park(current="v1.0")
        self.hour()
        self.assertEqual(self.run_once(), [self.CHECK])
        self.assertEqual(self.shown()["skipped"], {"version": "v1.1", "code": 0})
        self.park(latest="v1.2")
        self.hour()
        self.assertEqual(self.run_once(), [self.CHECK, self.UPDATE])
        self.assertEqual(self.park()["current"], "v1.2")

    def test_owner_has_updated_by_hand(self):
        self.park(latest="v1.1", update=23)
        self.run_once()
        self.park(current="v1.1", last={"at": "later", "code": 0, "version": "v1.1"})
        self.hour()
        self.run_once()
        self.assertIsNone(self.shown()["skipped"])

    def waits(self, count):
        waits = []
        for _ in range(count):
            self.run_once()
            waits.append(updater.load()["next"] - self.now)
            self.now += waits[-1]
        return waits

    def test_waits_get_longer_when_not_reached(self):
        self.park(check=20)
        self.assertEqual(self.waits(9), [300, 600, 1200, 2400, 4800, 9600, 19200, 21600, 21600])
        self.assertEqual(self.shown()["code"], 20)
        self.park(check=None)
        self.assertEqual(self.waits(1), [3600])
        self.park(check=20)
        self.assertEqual(self.waits(1), [300])

    def test_many_misses(self):
        updater.save(updater.load() | {"misses": 100_000})
        self.park(check=20)
        self.assertEqual(self.waits(1), [21600])

    def test_download_that_fails_is_tried_again(self):
        self.park(latest="v1.1", update=20)
        self.assertEqual(self.waits(2), [300, 600])
        self.assertIsNone(self.shown()["skipped"])
        self.asked()
        self.park(update=0)
        self.assertEqual(self.run_once(), [self.CHECK, self.UPDATE])

    def test_list_without_a_package_for_this_machine(self):
        self.park(check=21)
        self.assertEqual(self.waits(2), [300, 600])

    def test_older_version(self):
        self.park(check=26)
        self.assertEqual(self.run_once(), [self.CHECK])
        self.assertEqual(updater.load()["next"], self.now + updater.HOUR)

    def test_another_change_is_going_on(self):
        self.park(check=25)
        self.assertEqual(self.run_once(), [self.CHECK])
        self.park(check=None, latest="v1.1", update=25)
        self.assertEqual(self.run_once(), [self.CHECK, self.UPDATE])
        self.park(update=0)
        self.assertEqual(self.run_once(), [self.CHECK, self.UPDATE])
        self.assertEqual(self.park()["current"], "v1.1")

    def test_cut_off_in_the_middle(self):
        self.park(latest="v1.1")
        self.run_once()
        during = self.park()["during"]
        self.assertEqual(during, {"version": "v1.1", "code": 1})
        updater.save({"skipped": during})
        self.park(current="v1.0", last=None)
        self.assertEqual(self.run_once(), [self.CHECK])

    def test_clock_that_was_ahead(self):
        self.run_once()
        self.now -= 10 * 86400
        self.assertEqual(self.run_once(), [self.CHECK])

    def test_state_that_cannot_be_read(self):
        updater.save({})
        for text in ("", "{", "[]", "null", "7"):
            updater.STATE.write_text(text)
            self.assertEqual(self.run_once(), [self.CHECK], text)

    def test_status(self):
        self.assertEqual(self.shown(), {"on": True, "checked": None, "code": None, "latest": None, "skipped": None, "next": None})
        self.park(latest="v1.1", update=23)
        self.run_once()
        self.assertEqual(self.shown(), {"on": True, "checked": "1970-01-12T13:46:40Z", "code": 23, "latest": "v1.1",
                                        "skipped": {"version": "v1.1", "code": 23}, "next": "1970-01-12T14:46:40Z"})
        with contextlib.redirect_stdout(io.StringIO()) as said:
            updater.main(["status"])
        self.assertIn("v1.1：沒有通過檢查", said.getvalue())

    def test_on_and_off(self):
        with mock.patch.object(updater.subprocess, "run") as systemctl, contextlib.redirect_stdout(io.StringIO()):
            for word, verb in (("on", "enable"), ("off", "disable")):
                self.assertEqual(updater.main([word]), 0)
                self.assertEqual(systemctl.call_args.args[0], ["systemctl", verb, "--quiet", "--now", "octopark-auto-update.timer"])

    def test_wrong_commands(self):
        for words in ([], ["now"], ["on", "off"], ["status", "--xml"], ["run", "--from"]):
            with contextlib.redirect_stderr(io.StringIO()):
                self.assertEqual(updater.main(words), 2, words)


if __name__ == "__main__":
    unittest.main()
