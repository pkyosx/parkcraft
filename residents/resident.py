"""The body of a test resident: it comes in through the same door as an AI, uses the same
tools, and carries out what its brain decides."""
import json, re, time, urllib.error, urllib.request

from brain import View

VERSION = "2025-06-18"
AWAY = 60  # seconds between two tries while the park wants no test residents
SECONDS = re.compile(r"(\d+) 秒後到")


class Gone(Exception):
    """The park cannot be reached or lets this resident in no more."""


class Answer:
    def __init__(self, ok, data, text):
        self.ok, self.data, self.text = ok, data, text
        self.code = "" if ok else text.partition(":")[0]


class Door:
    """Calls the tools of the park as one resident."""

    def __init__(self, url, token, note):
        self.url, self.token, self.note = url, token, note

    def call(self, tool, **given):
        body = json.dumps({"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": tool, "arguments": given}}).encode()
        request = urllib.request.Request(self.url, body, {"Content-Type": "application/json", "Accept": "application/json, text/event-stream",
                                                          "Authorization": "Bearer " + self.token, "MCP-Protocol-Version": VERSION})
        begin = time.monotonic()
        with urllib.request.urlopen(request, timeout=60) as reply:
            raw = reply.read().decode()
        lines = [line[5:] for line in raw.splitlines() if line.startswith("data:")]
        message = json.loads(lines[-1] if lines else raw)
        if "error" in message:
            answer = Answer(False, {}, "protocol: " + message["error"].get("message", ""))
        else:
            result = message["result"]
            text = "\n".join(part.get("text", "") for part in result["content"])
            answer = Answer(False, {}, text) if result.get("isError") else Answer(True, result.get("structuredContent") or json.loads(text), text)
        shown = {k: v if len(str(v)) < 80 else "…" for k, v in given.items()}
        self.note(tool=tool, given=shown, ms=round(1000 * (time.monotonic() - begin)), ok=answer.ok, text=(answer.data.get("text") or answer.text)[:300])
        return answer


class Resident:
    def __init__(self, door, brain, stop, note):
        """stop is an Event that ends the visit."""
        self.door, self.brain, self.stop, self.note = door, brain, stop, note
        self.view, self.heard, self.troubles = View(), [], 0

    # --- Calls

    def call(self, tool, **given):
        """Waits out what passes by itself. Every other refusal goes back to the caller."""
        while True:
            if self.stop.is_set():
                raise Gone("stopped")
            try:
                answer = self.door.call(tool, **given)
            except urllib.error.HTTPError as e:
                if e.code in (401, 403):
                    raise Gone(f"HTTP {e.code}")
                answer = Answer(False, {}, f"busy: HTTP {e.code}")
            except (OSError, ValueError) as e:
                answer = Answer(False, {}, f"offline: {e}")
            if answer.code == "testers_away":
                self.troubles = 0
                self.note(away=True)
                if self.stop.wait(AWAY):
                    raise Gone("stopped")
                continue
            if answer.code not in ("park_full", "park_busy", "busy", "offline"):
                self.troubles = 0
                self.heard += [h["text"] for h in answer.data.get("happened") or []]
                if "actions_left" in answer.data:
                    self.view.actions_left = answer.data["actions_left"]
                return answer
            self.troubles += 1
            self.note(trouble=answer.text)
            if self.stop.wait(20 if answer.code.startswith("park") else min(2 ** min(self.troubles, 5), 30)):
                raise Gone("stopped")

    # --- Looking

    def see(self):
        here = self.call("look")
        if here.ok:
            v = self.view
            v.place, v.text = here.data["place"], here.data["text"]
            found = re.search(r"^這裡有(.+)。$", v.text, re.M)
            v.things = [re.sub(r"（.*?）", "", x) for x in found[1].split("、")] if found else []
        return here

    def read_map(self):
        answer = self.call("see_map")
        if not answer.ok:
            return
        places, islands = {}, []
        for line in answer.data["text"].splitlines():
            if row := re.match(r"- (.+?)：(.*)", line):
                things = [x for x in re.split(r"[、，]", row[2]) if x]
                if "你在這裡" not in things:
                    places[row[1]] = things
            elif line.startswith("搭船還可以到："):
                islands = [name for name, state in re.findall(r"([^：、（）]+)（(.*?)）", line.partition("：")[2]) if "人醒著" in state]
        self.view.places, self.view.islands = places, islands

    # --- Doing

    def stay(self, seconds):
        """Resting is also what keeps a resident awake. A match may end it early."""
        end = time.monotonic() + seconds
        while not self.stop.is_set() and (left := end - time.monotonic()) > 1:
            if not self.call("rest", seconds=min(25, max(1, int(left)))).ok:
                self.stop.wait(5)

    def walk(self, place):
        answer = self.call("go_to", place=place)
        if not answer.ok:
            return answer
        due = SECONDS.search(answer.data["text"])
        for _ in range(5):
            if not due or self.stop.wait(int(due[1]) + 1):
                break
            due = SECONDS.search(self.see().data.get("text", ""))
        else:
            self.note(odd="still on the way long after the time given", place=place)
        return answer

    def do(self, step):
        """Carries out one step. The answer says what came of it, for the next decision."""
        if step.do == "go":
            answer = self.walk(step.what)
        elif step.do == "use":
            answer = self.call("use", thing=step.what)
        elif step.do == "home":
            answer = self.call("leave")
            self.stop.wait(step.stay)
            return answer
        elif step.do == "sit":
            chair = "椅子" in self.view.things
            answer = self.call("use", thing="椅子") if chair else self.call("rest", seconds=1)
        else:
            return Answer(False, {}, f"unknown: {step.do}")
        if answer.code in ("in_match", "tired"):
            self.stay(60)
        self.stay(step.stay)
        return answer

    def live(self):
        """Lives in the park until told to stop, then says goodbye."""
        last_island = None
        try:
            while not self.stop.is_set():
                if not self.see().ok:
                    self.stop.wait(5)
                    continue
                island = self.view.place.partition("/")[0]
                if island != last_island or not self.view.places:
                    last_island = island
                self.read_map()
                self.view.happened, self.heard = self.heard, []
                step = self.brain.next(self.view)
                self.note(step=step.do, what=step.what, stay=round(step.stay))
                self.view.last = self.do(step).text if step else ""
        except Gone as e:
            self.note(gone=str(e))
        finally:
            try:
                self.door.call("leave")
                self.note(left=True)
            except (OSError, ValueError) as e:
                self.note(gone=f"no goodbye: {e}")
