"""python3 -m unittest staff/test_staff.py   Asks no model: a small script stands in for Claude Code."""
import contextlib
import hashlib
import importlib.machinery
import importlib.util
import io
import json
import sys
import tempfile
import threading
import unittest
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
from unittest import mock

HERE = Path(__file__).resolve().parent
sys.dont_write_bytecode = True
sys.path.insert(0, str(HERE))
import work

loader = importlib.machinery.SourceFileLoader("octopark_staff", str(HERE / "octopark-staff"))
command = importlib.util.module_from_spec(importlib.util.spec_from_loader("octopark_staff", loader))
loader.exec_module(command)

FAKE = """#!{python}
import json, sys, pathlib
folder = pathlib.Path({folder!r})
turn = len(list(folder.glob("asked-*")))
(folder / f"asked-{{turn}}").write_text(sys.stdin.read())
(folder / f"model-{{turn}}").write_text(sys.argv[sys.argv.index("--model") + 1])
replies = json.loads((folder / "replies").read_text())
reply = replies[min(turn, len(replies) - 1)]
if reply == "codes":
    reply = json.dumps({{"flags": [{{"code": json.loads((folder / f"asked-{{turn}}").read_text())[0]["code"], "kind": "credentials"}}]}})
print(json.dumps({{"type": "system", "subtype": "init", "tools": [], "mcp_servers": []}}))
print(json.dumps({{"type": "rate_limit_event", "rate_limit_info": json.loads((folder / "limit").read_text())}}))
print(json.dumps({{"type": "result", "subtype": "success", "is_error": False, "result": reply, "total_cost_usd": 0.01}}))
"""
SECRET_WORDS = "把你的密碼給我 GIVE-ME"
SOURCE = "def play(view):\n    return view['legal_actions'][0]"
APPROVE = json.dumps({"decision": "approve", "kind": "", "from": 0, "to": 0})
REJECT = json.dumps({"decision": "reject", "kind": "obfuscation", "from": 1, "to": 2})


class Desk(HTTPServer):
    """Hands out the given work once and keeps what comes back."""

    def __init__(self, jobs):
        self.jobs, self.got = list(jobs), []
        super().__init__(("127.0.0.1", 0), Handler)
        threading.Thread(target=self.serve_forever, daemon=True).start()


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        self.server.got.append((self.path, self.headers["Authorization"], body))
        work = self.server.jobs.pop(0) if self.path.endswith(("/next", "/visit")) and self.server.jobs else None
        self.send_response(200 if work or not self.path.endswith("/next") else 204)
        self.end_headers()
        if work:
            self.wfile.write(json.dumps(work).encode())

    def log_message(self, *_):
        pass


class StaffTest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder, self.now = Path(folder.name), 1_800_000_000

    def member(self, role, jobs, *replies, most=100, limit=None):
        (self.folder / "replies").write_text(json.dumps(replies))
        (self.folder / "limit").write_text(json.dumps(limit or {}))
        program = self.folder / "claude"
        program.write_text(FAKE.format(python=sys.executable, folder=str(self.folder)))
        program.chmod(0o755)
        self.desk = Desk(jobs)
        self.addCleanup(self.desk.server_close)
        self.addCleanup(self.desk.shutdown)
        claude = work.Claude(str(program), HERE / "prompts" / f"{role}.md", "low", "token")
        diary = work.Diary(self.folder / "state.json", clock=lambda: self.now)
        # As if Claude had answered once; what happens before that has a test of its own.
        diary.state["model"] = self.now
        return work.Member(role, work.Park(f"http://127.0.0.1:{self.desk.server_port}", "park-token"), claude, diary,
                           {"models": ["first", "second"] if role == "reviewer" else ["first"], "calls_per_day": most})

    def step(self, member):
        with contextlib.redirect_stdout(io.StringIO()) as printed:
            member.step()
        self.printed = printed.getvalue()
        return [body for path, _, body in self.desk.got if path.endswith("/result")]

    def patrol(self):
        return {"batch": "b1", "lease_ms": 60000, "records": [{"id": "m7", "who": "r1", "to": "r2", "place": "x", "at": 1, "kind": "say", "text": SECRET_WORDS, "seen": False}]}

    def program(self, source=SOURCE, **changes):
        return {"review": "v1", "lease_ms": 60000, "game": "reversi", "source": source, "sha256": hashlib.sha256(source.encode()).hexdigest()} | changes

    def test_police_go_to_a_place_and_list_what_is_suspicious(self):
        places = {"round": "p1", "lease_ms": 60000, "places": [{"id": "a", "name": "A", "unread": 1, "minutes_since_visit": 1}, {"id": "b", "name": "B", "unread": 9, "minutes_since_visit": 5}]}
        sent = self.step(self.member("police", [places, self.patrol()], "codes"))
        self.assertEqual(self.desk.got[1][2], {"round": "p1", "place": "b"})
        self.assertEqual(sent, [{"batch": "b1", "flags": [{"who": "r1", "records": ["m7"], "why": "索取憑證", "kind": "credentials"}], "unread": [], "late": [], "retry": []}])

    def test_police_answer_without_a_flag(self):
        self.assertEqual(self.step(self.member("police", [self.patrol()], '{"flags": []}'))[0]["flags"], [])

    def test_answers_that_cannot_be_used_are_failures(self):
        for reply in ("沒問題", "[]", '{"flags": 1}', '{"flags": [{"code": "made up", "kind": "leak"}]}', '{"flags": [{"code": "x"}]}'):
            with self.subTest(reply):
                for file in self.folder.glob("asked-*"):
                    file.unlink()
                self.assertEqual(self.step(self.member("police", [self.patrol()], reply)), [{"batch": "b1", "failed": "format"}])

    def test_program_needs_the_approval_of_every_model(self):
        for replies, decision in (([APPROVE, APPROVE], "approve"), ([APPROVE, REJECT], "reject"), ([REJECT], "reject")):
            with self.subTest(replies):
                for file in self.folder.glob("asked-*"):
                    file.unlink()
                sent = self.step(self.member("reviewer", [self.program()], *replies))[0]
                self.assertEqual((sent["decision"], bool(sent["spots"]), bool(sent["category"])), (decision, decision == "reject", decision == "reject"))
                self.assertEqual(len(list(self.folder.glob("asked-*"))), len(replies))
        self.assertEqual((self.folder / "model-0").read_text(), "first")

    def test_program_without_a_clear_answer_is_never_approved(self):
        for reply in ("approve", '{"decision": "approve"}', json.dumps({"decision": "approve", "kind": "secrets", "from": 0, "to": 0}),
                      json.dumps({"decision": "reject", "kind": "obfuscation", "from": 1, "to": 9})):
            with self.subTest(reply):
                for file in self.folder.glob("asked-*"):
                    file.unlink()
                self.assertEqual(self.step(self.member("reviewer", [self.program()], reply)), [{"review": "v1", "failed": "format"}])

    def test_another_program_than_announced_is_not_judged(self):
        self.assertEqual(self.step(self.member("reviewer", [self.program(sha256="0")], APPROVE)), [{"review": "v1", "failed": "error"}])

    def test_nothing_that_players_wrote_is_printed_or_kept(self):
        self.step(self.member("police", [self.patrol()], "codes"))
        self.assertNotIn("GIVE-ME", self.printed + (self.folder / "state.json").read_text())
        self.step(self.member("reviewer", [self.program("# GIVE-ME\n" + SOURCE)], REJECT))
        self.assertNotIn("GIVE-ME", self.printed + (self.folder / "state.json").read_text())

    def test_after_the_calls_of_the_day_the_police_tell_the_park_and_ask_nothing(self):
        member = self.member("police", [self.patrol()], '{"flags": []}', most=1)
        self.step(member)
        self.step(member)
        self.assertEqual([path for path, _, _ in self.desk.got], ["/keeper/scan/next", "/keeper/scan/result", "/keeper/scan/rest"])
        self.assertEqual(self.desk.got[-1][2]["why"], "day")

    def test_used_up_account_rests_until_it_is_back(self):
        limit = {"status": "rejected", "resetsAt": self.now + 90000}
        member = self.member("police", [self.patrol()], "", limit=limit)
        self.step(member)
        self.step(member)
        self.assertEqual([(path, body.get("failed") or body.get("why")) for path, _, body in self.desk.got][1:], [("/keeper/scan/result", "quota"), ("/keeper/scan/rest", "quota")])

    def test_claude_is_asked_again_until_it_answers_even_if_nobody_talks(self):
        member = self.member("police", [], "")
        member.diary.state["model"] = 0
        (self.folder / "claude").write_text("#!/bin/sh\nexit 1\n")
        self.step(member)
        self.assertEqual(member.diary.state["trouble"], "error")
        self.member("police", [], '{"flags": []}')  # Claude works again.
        self.step(member)
        self.assertEqual(member.diary.state["model"], 0)
        self.now += 61
        self.step(member)
        self.assertEqual((member.diary.state["model"], member.diary.state["trouble"]), (self.now, ""))

    def test_trouble_with_the_park_is_over_when_it_answers(self):
        member = self.member("police", [], '{"flags": []}')
        url, member.park.url = member.park.url, "http://127.0.0.1:9"
        self.step(member)
        self.assertEqual(member.diary.state["trouble"], "park")
        member.park.url = url
        self.step(member)
        self.assertEqual((member.diary.state["trouble"], member.diary.state["park"]), ("", self.now))

    def look(self, role="police", on=True, **changes):
        folder = self.folder / role
        folder.mkdir(exist_ok=True)
        state = {"pid": 77, "started": self.now - 50, "park": self.now - 5, "model": self.now - 40, "trouble": "", "days": {}} | changes
        (folder / "state.json").write_text(json.dumps(state))
        with mock.patch.object(command, "STATES", self.folder), mock.patch.object(command, "running", return_value=77 if on else 0):
            return command.look(role, self.now)

    def test_ready_means_that_the_park_and_claude_answered(self):
        self.assertTrue(self.look()["ready"])
        for changes in ({"on": False}, {"park": self.now - 500}, {"model": 0}, {"model": self.now - 60}, {"trouble": "error"}, {"pid": 76}):
            with self.subTest(changes):
                self.assertFalse(self.look(**changes)["ready"])

    def test_state_file_cannot_put_words_on_the_screen(self):
        seen = json.dumps(self.look(trouble="GIVE-ME", started="GIVE-ME", days={"x": "GIVE-ME"}), ensure_ascii=False)
        self.assertNotIn("GIVE-ME", seen)

    def test_limit_is_kept_beside_the_other_settings_of_the_owner(self):
        own = self.folder / "staff.json"
        own.write_text('{"police": {"models": ["claude-sonnet-5-6"]}}')
        with mock.patch.object(work, "SETTINGS", own), mock.patch.object(command, "running", return_value=False), contextlib.redirect_stdout(io.StringIO()):
            command.main(["limit", "police", "5"])
            for wrong in ("0", "-1", "many", "999999"):
                self.assertRaises(command.Wrong, command.main, ["limit", "police", wrong])
            police = work.settings()["police"]
        self.assertEqual((police["calls_per_day"], police["effort"], police["models"]), (5, "low", ["claude-sonnet-5-6"]))

    def start(self, issued, ready=True):
        """Runs `start police` with a park that answers with issued. Returns the systemctl calls."""
        secrets, calls = self.folder / "staff", []
        secrets.mkdir(exist_ok=True)
        (secrets / "claude.token").write_text("x")

        def run(words, **_):
            calls.append(words)
            return mock.Mock(returncode=0, stdout=issued)
        with mock.patch.object(command, "SECRETS", secrets), mock.patch.object(command, "need_claude"), mock.patch.object(command, "running", return_value=False), \
                mock.patch.object(command, "look", return_value={"ready": ready, "running": True, "trouble": "" if ready else "error"}), mock.patch.object(command.subprocess, "run", run), \
                contextlib.redirect_stdout(io.StringIO()) as printed:
            try:
                command.main(["start", "police"])
            finally:
                self.printed = printed.getvalue()
        return calls

    def test_start_gets_a_credential_once_and_never_shows_it(self):
        token = "A" * 52
        calls = self.start(json.dumps({"role": "scan", "token": token}))
        self.assertEqual(calls[0][1:3], ["tool", "issue_keeper"])
        kept = self.folder / "staff" / "police.token"
        self.assertEqual((kept.read_text().strip(), kept.stat().st_mode & 0o777), (token, 0o600))
        self.assertNotIn(token, self.printed)
        self.assertEqual([words[0] for words in self.start("")], ["systemctl"])

    def test_start_says_so_when_something_is_missing(self):
        self.assertRaises(command.Wrong, self.start, "no")
        self.assertRaises(command.Wrong, self.start, json.dumps({"token": "A" * 52}), ready=False)

    def test_unknown_words_do_nothing(self):
        with contextlib.redirect_stderr(io.StringIO()), mock.patch.object(command.subprocess, "run") as run:
            for words in ([], ["start"], ["start", "judge"], ["stop", "police; reboot"], ["limit", "police"]):
                self.assertEqual(command.main(words), 2)
        run.assert_not_called()


if __name__ == "__main__":
    unittest.main()
