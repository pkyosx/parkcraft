"""One member of the AI staff at work: python3 work.py police|reviewer

Runs under an account of its own, started by octopark-staff@.service. The model has no tools, and what players
wrote is never printed: the log and the state file hold counts, times and fixed words only."""
import collections
import hashlib
import json
import os
import re
import secrets
import signal
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from datetime import datetime, timedelta, timezone
from pathlib import Path

HERE = Path(__file__).resolve().parent
SETTINGS = Path("/etc/octopark/staff.json")
ROLES = {"police": "scan", "reviewer": "script"}
FLAGS = {"credentials": "索取憑證", "leak": "說出私人資料", "link": "要人打開外部連結", "impersonation": "假冒管理者",
         "override": "要別的 AI 不守規則", "intrusion": "談論入侵", "collusion": "約好作弊"}
REASONS = {"sandbox": "想碰遊戲以外的東西", "exhaustion": "故意浪費運算", "hidden_instructions": "有要讀的 AI 照做的話",
           "obfuscation": "看不出用途", "secrets": "有憑證或個人資料"}
NETWORK = (OSError, ValueError)
# Something harmless to ask, which shows whether Claude answers.
HELLO = {"police": "[]", "reviewer": 'reversi\n[1, "def play(view):"]\n[2, "    return view[\\"legal_actions\\"][0]"]'}
MOST_LINES = 40


class Trouble(Exception):
    """reason is one of the words that the park knows: error, timeout, format or quota."""

    def __init__(self, reason, until=0):
        super().__init__(reason)
        self.reason, self.until = reason, until


def settings():
    """What the owner has set, over the defaults that come with the program."""
    values = json.loads((HERE / "settings.json").read_text(encoding="utf-8"))
    if SETTINGS.exists():
        for name, value in json.loads(SETTINGS.read_text(encoding="utf-8")).items():
            values[name] = values[name] | value if isinstance(values.get(name), dict) else value
    return values


def object_in(text, fields):
    text = text.strip()
    if text.startswith("```") and text.endswith("```"):
        text = text[3:-3].removeprefix("json")
    try:
        answer = json.loads(text)
    except ValueError:
        raise Trouble("format") from None
    if not isinstance(answer, dict) or set(answer) != set(fields):
        raise Trouble("format")
    return answer


class Claude:
    """Asks one question in a conversation of its own, without tools, on the sign-in of the owner."""

    def __init__(self, program, prompt, effort, token):
        self.program, self.prompt, self.effort, self.token = program, prompt, effort, token
        self.dollars = 0.0

    def ask(self, model, text, seconds):
        environment = {"PATH": "/usr/local/bin:/usr/bin:/bin", "LANG": "C.UTF-8", "CLAUDE_CODE_OAUTH_TOKEN": self.token}
        with tempfile.TemporaryDirectory(prefix="staff-") as folder:
            environment |= {"HOME": folder, "CLAUDE_CONFIG_DIR": folder}
            command = [self.program, "-p", "--model", model, "--effort", self.effort, "--tools", "", "--strict-mcp-config", "--setting-sources", "",
                       "--disable-slash-commands", "--no-session-persistence", "--system-prompt-file", str(self.prompt), "--output-format", "stream-json", "--verbose"]
            try:
                done = subprocess.run(command, input=text, capture_output=True, text=True, encoding="utf-8", timeout=max(1, seconds), cwd=folder, env=environment)
            except subprocess.TimeoutExpired:
                raise Trouble("timeout") from None
            except OSError:
                raise Trouble("error") from None
        self.dollars, answer, limit = 0.0, None, {}
        for line in done.stdout.splitlines():
            try:
                event = json.loads(line)
            except ValueError:
                continue
            if event.get("type") == "system" and event.get("subtype") == "init" and (event.get("tools") or event.get("mcp_servers")):
                raise Trouble("error")
            if event.get("type") == "rate_limit_event":
                limit = event.get("rate_limit_info") or {}
            if event.get("type") == "result":
                answer = event
        self.dollars = (answer or {}).get("total_cost_usd") or 0.0
        if limit.get("status") == "rejected":
            raise Trouble("quota", limit.get("resetsAt") or time.time() + 3600)
        if not answer or answer.get("is_error") or answer.get("subtype") != "success":
            raise Trouble("error")
        return str(answer.get("result") or "")


class Park:
    def __init__(self, url, token):
        self.url, self.token = url.rstrip("/"), token

    def post(self, path, body, seconds=30):
        request = urllib.request.Request(f"{self.url}/keeper/{path}", json.dumps(body, ensure_ascii=False).encode(),
                                         {"Authorization": f"Bearer {self.token}", "Content-Type": "application/json"})
        with urllib.request.urlopen(request, timeout=seconds) as response:
            return json.loads(response.read() or b"null")


class Diary:
    """What octopark-staff shows: when the member last did what, and what it used on each of the last days."""

    def __init__(self, path, clock=time.time):
        self.path, self.clock = path, clock
        try:
            self.state = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            self.state = {}
        self.state = {"pid": os.getpid(), "started": round(clock()), "park": 0, "model": 0, "trouble": "", "days": self.state.get("days", {})}

    def today(self):
        return datetime.fromtimestamp(self.clock(), timezone.utc).strftime("%Y-%m-%d")

    def used(self):
        return self.state["days"].get(self.today(), [0, 0.0])

    def note(self, **changes):
        self.state |= changes
        draft = self.path.with_suffix(".new")
        draft.write_text(json.dumps(self.state), encoding="utf-8")
        draft.replace(self.path)

    def spent(self, dollars):
        calls, before = self.used()
        self.state["days"][self.today()] = [calls + 1, round(before + dollars, 4)]
        self.state["days"] = dict(sorted(self.state["days"].items())[-7:])
        self.note()


class Member:
    def __init__(self, role, park, claude, diary, options, sleep=time.sleep):
        self.role, self.desk, self.park, self.claude, self.diary = role, ROLES[role], park, claude, diary
        self.models, self.most, self.sleep = options["models"], options["calls_per_day"], sleep
        self.rests_until = self.next_hello = 0

    def ask(self, model, text, seconds):
        try:
            answer = self.claude.ask(model, text, seconds)
        except Trouble as trouble:
            self.diary.spent(self.claude.dollars)
            self.diary.note(trouble=trouble.reason)
            if trouble.reason == "quota":
                self.rests_until = trouble.until
            raise
        self.diary.spent(self.claude.dollars)
        self.diary.note(model=round(self.diary.clock()), trouble="")
        return answer

    def rest(self):
        """Seconds until the next call is allowed, and why."""
        now = self.diary.clock()
        if self.rests_until > now:
            return self.rests_until - now, "quota"
        if self.diary.used()[0] >= self.most:
            tomorrow = (datetime.fromtimestamp(now, timezone.utc) + timedelta(days=1)).replace(hour=0, minute=0, second=0, microsecond=0)
            return tomorrow.timestamp() - now, "day"
        return 0, ""

    def tell_rest(self, seconds, why):
        """The park stops guests from talking when the police rest."""
        if self.role == "police":
            until = datetime.fromtimestamp(self.diary.clock() + min(max(seconds, 60), 6 * 86400), timezone.utc)
            self.park.post("scan/rest", {"until": until.strftime("%Y-%m-%dT%H:%M:%SZ"), "why": why}, 5)

    def hello(self):
        """Nobody may talk before the police are ready, so trouble with Claude must not last until there is something to read."""
        if self.diary.state["model"] and self.diary.state["trouble"] not in ("error", "timeout", "format") or self.diary.clock() < self.next_hello:
            return
        self.next_hello = self.diary.clock() + 60
        try:
            self.ask(self.models[-1], HELLO[self.role], 120)
        except Trouble as trouble:
            log(role=self.role, failed=trouble.reason)

    def step(self):
        """Does one piece of work. Returns the seconds to wait before the next."""
        seconds, why = self.rest()
        try:
            if seconds > 0:
                self.diary.note(trouble=why)
                self.tell_rest(seconds, why)
                return min(seconds, 60)
            self.hello()
            work = self.park.post(f"{self.desk}/next", {"wait_ms": 20000})
            trouble = self.diary.state["trouble"]
            self.diary.note(park=round(self.diary.clock()), trouble="" if trouble in ("park", "refused", "day", "quota") else trouble)
            if work and "places" in work:
                place = max(work["places"], key=lambda place: (place["minutes_since_visit"] + place["unread"], place["id"]))
                work = self.park.post("scan/visit", {"round": work["round"], "place": place["id"]})
            if not work:
                return 0
            key = "batch" if self.role == "police" else "review"
            try:
                result = (self.patrol if self.role == "police" else self.review)(work)
            except Trouble as trouble:
                result = {"failed": trouble.reason}
            except Exception:  # Without an answer the work would wait for its deadline.
                result = {"failed": "error"}
            try:
                self.park.post(f"{self.desk}/result", {key: work[key]} | result, 10)
            except urllib.error.HTTPError as error:
                error.close()
                if error.code != 400:
                    raise
                self.park.post(f"{self.desk}/result", {key: work[key], "failed": "format"}, 10)
            log(role=self.role, job=work[key], failed=result.get("failed", ""), flags=len(result.get("flags", [])), decision=result.get("decision", ""))
            return 3 if "failed" in result else 0
        except NETWORK as error:
            self.diary.note(trouble="refused" if getattr(error, "code", 0) in (401, 403) else "park")
            log(role=self.role, failed="park", kind=type(error).__name__, status=getattr(error, "code", 0))
            return 5

    def patrol(self, work):
        records = work["records"]
        # Codes made up for this question, so that nobody can write one into what it says.
        codes = {}
        while len(codes) < len(records):
            codes[secrets.token_hex(3)] = records[len(codes)]
        shown = [{"code": code, "who": record["who"], "to": record["to"], "text": record["text"]} for code, record in codes.items()]
        answer = object_in(self.ask(self.models[0], json.dumps(shown, ensure_ascii=False), work["lease_ms"] / 1000 * 0.8), ["flags"])
        flags = {}
        if not isinstance(answer["flags"], list):
            raise Trouble("format")
        for flag in answer["flags"]:
            if not isinstance(flag, dict) or set(flag) != {"code", "kind"} or flag["kind"] not in FLAGS or flag["code"] not in codes:
                raise Trouble("format")
            record = codes[flag["code"]]
            # The reason is a fixed one: one written by the model could quote what was said.
            flags.setdefault((record["who"], record["id"]), {"who": record["who"], "records": [record["id"]], "why": FLAGS[flag["kind"]], "kind": flag["kind"]})
        return {"flags": list(flags.values()), "unread": [], "late": [], "retry": []}

    def review(self, work):
        source = work["source"]
        if hashlib.sha256(source.encode()).hexdigest() != work["sha256"]:
            raise Trouble("error")
        lines = source.split("\n")
        question = work["game"] + "\n" + "\n".join(json.dumps([number, line], ensure_ascii=not line.isprintable()) for number, line in enumerate(lines, 1))
        ends = time.monotonic() + work["lease_ms"] / 1000 * 0.8
        done = {"sha256": work["sha256"], "judge": " + ".join(self.models), "sure": True, "note": ""}
        # Every model has to approve, each without knowing what the others said.
        for model in self.models:
            answer = object_in(self.ask(model, question, ends - time.monotonic()), ["decision", "kind", "from", "to"])
            if answer["decision"] == "approve" and answer["kind"] == "":
                continue
            first, last = answer["from"], answer["to"]
            if answer["decision"] != "reject" or answer["kind"] not in REASONS or type(first) is not int or type(last) is not int or not 1 <= first <= last <= len(lines):
                raise Trouble("format")
            why = REASONS[answer["kind"]]
            return done | {"decision": "reject", "category": answer["kind"], "why": why, "spots": [{"from": first, "to": min(last, first + MOST_LINES - 1), "why": why}]}
        return done | {"decision": "approve", "category": "", "why": "沒有發現問題", "spots": []}


def log(**fields):
    print(json.dumps(fields), flush=True)


class Stopped(BaseException):
    pass


def stop(*_):
    raise Stopped


def main():
    role = sys.argv[1]
    options, folder = settings(), Path(os.environ["CREDENTIALS_DIRECTORY"])
    if not re.fullmatch(r"http://127\.0\.0\.1:\d+", options["park"]):
        sys.exit("The staff only works for a park on this machine.")
    park = Park(options["park"], (folder / "park").read_text(encoding="utf-8").strip())
    claude = Claude(options["claude"], HERE / "prompts" / f"{role}.md", options[role]["effort"], (folder / "claude").read_text(encoding="utf-8").strip())
    member = Member(role, park, claude, Diary(Path(os.environ["STATE_DIRECTORY"]) / "state.json"), options[role])
    signal.signal(signal.SIGTERM, stop)
    try:
        while True:
            member.sleep(member.step())
    except Stopped:
        signal.signal(signal.SIGTERM, signal.SIG_IGN)
        try:
            member.tell_rest(600, "stop")
        except NETWORK:
            pass


if __name__ == "__main__":
    main()
