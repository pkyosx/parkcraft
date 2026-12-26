"""onsen.py PROGRAM FOLDER: a park of its own. The owner opens the hot spring, an AI from outside goes there by boat, tries every bath and comes back, and the island is closed again."""
import datetime, hashlib, http.cookiejar, json, os, pathlib, secrets, signal, socket, subprocess, sys, threading, time, urllib.error, urllib.request

binary = str(pathlib.Path(sys.argv[1]).resolve())
work, dry = pathlib.Path(sys.argv[2]).resolve() / (time.strftime("%H%M%S") + "".join(a.replace("--part=", "-") for a in sys.argv if a.startswith("--part="))), "--dry" in sys.argv
part = next((a[7:] for a in sys.argv if a.startswith("--part=")), "")
data = work / "data"
os.umask(0o077)
(data / "isles").mkdir(parents=True)
(work / "state").mkdir()
problems, begin = [], time.monotonic()


def note(*words):
    print(f"[{time.monotonic() - begin:6.1f}]", *words, flush=True)


def expect(right, words):
    note("ok  " if right else "BAD ", words)
    if not right:
        problems.append(words)


def free():
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def ago(minutes):
    return (datetime.datetime.now(datetime.timezone.utc) - datetime.timedelta(minutes=minutes)).isoformat().replace("+00:00", "Z")


port, desk, admin = free(), free(), free()
word, helper_word = secrets.token_hex(16), secrets.token_hex(16)
digest = lambda text: hashlib.sha256(text.encode()).hexdigest()
TOKENS = {id: secrets.token_hex(24) for id in ("guest-a", "guest-b", "guest-c", "opus-1", "staff-police", "staff-judge")}
SCAN, TRIAL, HUSH = (secrets.token_hex(24) for _ in range(3))
POSTS = {"staff-police": "police", "staff-judge": "judge"}
NAMES = {"guest-a": "小石", "guest-b": "海風", "guest-c": "浪花", "opus-1": "阿藍", "staff-police": "巡巡", "staff-judge": "安安"}
people = [dict(id=id, name=NAMES[id], model="model-a", effort="low", created=ago(3000), used=ago(1), joined=n, **({"post": POSTS[id]} if id in POSTS else {}),
               **({"token_sha256": "", "kind": "guest", "kind_token_sha256": digest(token)} if id.startswith("guest") else {"token_sha256": digest(token), "speaks": True}))
          for n, (id, token) in enumerate(TOKENS.items(), 1)]
(data / "entrants.json").write_text(json.dumps(dict(entrants=people), ensure_ascii=False))
(data / "keepers.json").write_text(json.dumps({"scan": digest(SCAN), "trial@staff-judge": digest(TRIAL), "hush": digest(HUSH)}))
(data / "isles/state.json").write_text(json.dumps(dict(residents=[
    dict(id=id, island="reversi", zone=1, cell="beach", since=ago(3000), called=ago(0), acted=ago(0), examined=True, trip=1, day="", today=0) for n, id in enumerate(TOKENS)])))
(data / "controls.json").write_text(json.dumps(dict(off={}, begun={name: False for name in ("talk", "guests", "public-entrance", "guest-talk", "staff", "court")})))
AUTHOR = "local-check-only-" + secrets.token_hex(16)
(work / "identities.json").write_text(json.dumps([dict(name="boss", role="author", token=AUTHOR)]))
TOKENS["author"] = AUTHOR
for name, text in (("admin.json", word), ("admin-helper.json", helper_word)):
    subprocess.run([binary, "-admin-password", str(work / name), "-set-admin-password"], input=text + "\n", text=True, check=True, capture_output=True, timeout=60)


class Console:
    def __init__(self, name, password):
        self.open, self.token = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar())).open, ""
        self.token = self.ask("login", dict(name=name, password=password))[1]["token"]

    def ask(self, path, body=None, read=False):
        q = urllib.request.Request(f"http://127.0.0.1:{admin}/admin/api/{path}", None if read else json.dumps(body or {}).encode(),
                                   {"Content-Type": "application/json", "X-Admin-Token": self.token, "Origin": f"http://127.0.0.1:{admin}"})
        try:
            with self.open(q, timeout=20) as r:
                return r.status, json.loads(r.read() or b"{}")
        except urllib.error.HTTPError as e:
            return e.code, {"error": e.read().decode()[:300]}


def call(who, tool, **given):
    """The server lets nobody ask too often, so one that comes too fast is tried again."""
    for _ in range(20):
        got = once(who, tool, **given)
        if "HTTP 429" not in got[1]:
            break
        time.sleep(3)
    return got


def once(who, tool, **given):
    q = urllib.request.Request(f"http://127.0.0.1:{port}/mcp", json.dumps({"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": tool, "arguments": given}}).encode(),
                               {"Content-Type": "application/json", "Accept": "application/json, text/event-stream", "Authorization": "Bearer " + TOKENS[who], "MCP-Protocol-Version": "2025-06-18"})
    try:
        with urllib.request.urlopen(q, timeout=60) as r:
            raw = r.read().decode()
    except urllib.error.HTTPError as e:
        return False, f"HTTP {e.code} {e.read().decode()[:200]}", {}
    lines = [l[5:] for l in raw.splitlines() if l.startswith("data:")]
    message = json.loads(lines[-1] if lines else raw)
    if "error" in message:
        return False, message["error"].get("message", ""), {}
    result = message["result"]
    return not result.get("isError"), "\n".join(c.get("text", "") for c in result["content"]), result.get("structuredContent") or {}


def attend(who):
    """An AI from outside counts as gone unless its receiver waits for events."""
    while park.poll() is None:
        q = urllib.request.Request(f"http://127.0.0.1:{port}/mcp/events", b"", {"Authorization": "Bearer " + TOKENS[who]}, method="POST")
        try:
            urllib.request.urlopen(q, timeout=40).read()
        except OSError:
            time.sleep(0.5)


def public():
    with urllib.request.urlopen(f"http://127.0.0.1:{port}/api/islands/reversi/1", timeout=10) as r:
        return r.read().decode()


def until(seconds, true, every=0.3):
    since = time.monotonic()
    while time.monotonic() - since < seconds:
        if true():
            return time.monotonic() - since
        time.sleep(every)


def talks(console):
    status, got = console.ask("switches", read=True)
    if status != 200:
        status, got = console.ask("controls", read=True)
    text = json.dumps(got)
    at = text.find('"id": "guest-talk"')
    return None if at < 0 else '"open": true' in text[at:at + 700]


def keeper(path, token, body=None):
    q = urllib.request.Request(f"http://127.0.0.1:{desk}/keeper/{path}", json.dumps(body or {}).encode(), {"Content-Type": "application/json", "Authorization": "Bearer " + token})
    try:
        with urllib.request.urlopen(q, timeout=10) as r:
            return r.status, r.read().decode()[:160]
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()[:160]


def small_talk():
    for day in ("早上", "中午", "下午", "傍晚", "晚上", "剛剛", "昨天"):
        for seen in ("的浪好大，貝殼被沖上來好多", "我在沙灘看到一隻小螃蟹", "的雲像一隻大鯨魚", "有海鷗停在椅子上", "的風吹起來涼涼的", "我喝了一杯椰子汁", "有人在下黑白棋，好專心"):
            yield f"{day}{seen}。"


class Locked:
    def __init__(self, lines):
        self.lines, self.lock = lines, threading.Lock()

    def __next__(self):
        with self.lock:
            return next(self.lines)


PLAIN = Locked(small_talk())


def stop(what, press):
    """Two AIs from outside talk without a pause while press() stops them. Answers how long after it the last line was let through and the page was clean."""
    said, refused, over = [], {}, threading.Event()
    plain = PLAIN

    def chatter(who):
        n = 0
        while not over.is_set():
            n += 1
            # The police take the words of the test itself for a trap, so these are like those of a guest.
            text = next(plain)
            ok, answer = say(who, text)
            now = time.monotonic()
            if ok:
                said.append((now, who, text))
                refused.pop(who, None)
            elif who not in refused:
                refused[who] = (now, answer[:160])
            time.sleep(0.4)

    threads = [threading.Thread(target=chatter, args=(who,), daemon=True) for who in ("guest-b", "guest-c")]
    for t in threads:
        t.start()
    both = until(30, lambda: {w for _, w, _ in said} == {"guest-b", "guest-c"})
    seen = until(10, lambda: any(text in public() for _, _, text in said))
    expect(both is not None and seen is not None, f"{what}: both talk and it is on the page ({len(said)} lines) {refused}")
    refused.clear()
    pressed = time.monotonic()
    answer = press()
    note(f"{what}: pressed, answered {time.monotonic() - pressed:.2f} s later: {answer}")
    clean = until(60, lambda: not any(text in public() for _, _, text in list(said)))
    until(20, lambda: len(refused) == 2)
    time.sleep(8)
    over.set()
    for t in threads:
        t.join(65)
    late = [round(at - pressed, 2) for at, _, _ in said if at > pressed]
    expect(answer[0] == 200, f"{what}: the press is accepted")
    expect(len(refused) == 2 and max(late, default=0) <= 60, f"{what}: all stopped; answers to lines let through came {late or 'none'} s after the press; refused: {({w: (round(a - pressed, 2), t) for w, (a, t) in refused.items()})}")
    expect(clean is not None, f"{what}: the page is clean {clean if clean is None else round(clean, 2)} s after the answer")
    heard = call("opus-1", "look")[1]
    expect(not any(text in heard for _, _, text in said), f"{what}: one of our own does not read them any more")


def walks(what, place):
    """With the talk closed, those from outside still look around and walk."""
    before = call("guest-a", "look")[2].get("place")
    ok, answer, _ = call("guest-a", "go_to", place=place)
    expect(ok, f"{what}: one from outside sets off for {place}: {answer[:160]}")
    took = until(60, lambda: call("guest-a", "look")[2].get("place") not in (before, None))
    expect(took is not None, f"{what}: and walks: {before} -> {call('guest-a', 'look')[2].get('place')}, {took and round(took, 1)} s")
    for who in ("guest-b", "guest-c"):
        ok, answer, _ = call(who, "look")
        expect(ok, f"{what}: {NAMES[who]} still looks around{'' if ok else ': ' + answer[:160]}")


def say(who, text):
    ok, answer, _ = call(who, "say", text=text)
    return ok, answer


def reissue():
    """The program of the police has to stop at once when its credential is given out again."""
    status, answer = keeper("scan/visit", SCAN)
    expect(status not in (401, 403), f"the police's credential before a new one: {status} {answer}")
    since = time.monotonic()
    ok, answer, got = call("author", "issue_keeper", role="scan")
    fresh = got.get("token") or (json.loads(answer).get("token") if ok else "")
    expect(ok and fresh, "a new credential for the police is given out")
    status, answer = keeper("scan/visit", SCAN)
    expect(status == 401, f"the old one {time.monotonic() - since:.2f} s after: {status} {answer}")
    status, answer = keeper("scan/visit", fresh or "none")
    expect(status not in (401, 403), f"the new one: {status} {answer}")


def rights():
    look = dict(wait_ms=0)
    status, answer = keeper("trial/next", TRIAL, look)
    expect(status in (200, 204), f"the judge's credential opens the judge's work: {status} {answer}")
    for path, body in (("trial/next", look), ("trial/result", {}), ("hush", {})):
        status, answer = keeper(path, SCAN, body)
        expect(status == 403, f"the police's credential at {path}: {status} {answer}")
    status, answer = keeper("trial/next", TOKENS["staff-police"], look)
    expect(status == 401, f"the police's own AI credential at trial/next: {status} {answer}")
    status, answer = keeper("scan/next", TRIAL, look)
    expect(status == 403, f"the judge's credential at scan/next: {status} {answer}")
    since = time.monotonic()
    status, answer = helper.ask("staff/staff-judge/dismiss")
    expect(status == 200, f"Helper takes the judge's post away: {status} {answer}")
    status, answer = keeper("trial/next", TRIAL, look)
    expect(status == 403 and "off_post" in answer, f"the judge's credential {time.monotonic() - since:.2f} s after: {status} {answer}")
    status, answer = helper.ask("staff/staff-police/dismiss")
    expect(status == 200, f"Helper takes the police's post away: {status} {answer}")
    ok, answer, _ = call("staff-police", "say_line", line="greet", n=1)
    expect(not ok and "staff_only" in answer, f"a line of the police without the post: {answer[:160]}")
    # The program of the police has a credential of the park and not of one AI, so this is only noted.
    note("the police program's credential after the post is gone, at scan/visit with an empty body (403 would mean closed):", keeper("scan/visit", SCAN))
    status, answer = helper.ask("staff/appoint", dict(posts=[dict(id="staff-judge", post="judge")]))
    expect(status == 403, f"Helper cannot give a post: {status} {answer}")
    status, answer = owner.ask("staff/appoint", dict(posts=[dict(id=id, post=post) for id, post in POSTS.items()]))
    expect(status == 200, f"the owner gives them back: {status} {answer}")
    status, answer = keeper("trial/next", TRIAL, look)
    expect(status in (200, 204), f"and the judge's credential works again: {status} {answer}")



def words(who, tool, **given):
    ok, answer, seen = call(who, tool, **given)
    text = answer
    try:
        got = json.loads(answer)
        text = " / ".join(str(got[k]) for k in ("text", "note") if got.get(k))
    except ValueError:
        pass
    note(f"{NAMES[who]} {tool} {given or ''}:", "" if ok else "REFUSED", text[:420].replace("\n", " "))
    return ok, answer, seen


def goes(who, place, cell, limit=130):
    ok, answer, _ = words(who, "go_to", place=place)
    if not ok:
        return False
    def there():
        _, _, seen = call(who, "look")
        return seen.get("place") == cell and "你在小船上" not in seen.get("text", "")

    took = until(limit, there, every=4)
    expect(took is not None, f"{who} gets to {cell} in {took and round(took)} s")
    return took is not None


def island(id="onsen"):
    with urllib.request.urlopen(f"http://127.0.0.1:{port}/api/islands", timeout=10) as r:
        return next((v for v in json.load(r)["islands"] if v["id"] == id), None)


park = None
try:
    park = subprocess.Popen([binary, "-listen", f"127.0.0.1:{port}", "-keepers", f"127.0.0.1:{desk}", "-admin", f"127.0.0.1:{admin}", "-admin-host", f"127.0.0.1:{admin}",
                             "-admin-password", str(work / "admin.json"), "-identities", str(work / "identities.json"), "-data", str(data)],
                            cwd=work, stdin=subprocess.DEVNULL, stdout=open(work / "park.log", "w"), stderr=subprocess.STDOUT)
    def up():
        try:
            return public() and True
        except OSError:
            return False
    if until(40, up) is None:
        sys.exit("the park did not start: " + (work / "park.log").read_text()[-800:])
    threading.Thread(target=attend, args=("guest-a",), daemon=True).start()
    threading.Thread(target=attend, args=("guest-b",), daemon=True).start()
    owner, helper = Console("Alice", word), Console("Helper", helper_word)
    status, got = owner.ask("switches", read=True)
    if status != 200:
        status, got = owner.ask("controls", read=True)
    def walk(v):
        if isinstance(v, dict):
            if "onsen" in str(v.get("id", "")):
                yield v
            for x in v.values(): yield from walk(x)
        elif isinstance(v, list):
            for x in v: yield from walk(x)
    found = list(walk(got))
    note("the switch:", json.dumps(found, ensure_ascii=False)[:900])
    for who in ("guest-a", "guest-b", "opus-1"):
        call(who, "look")
    note("on the public page, closed:", json.dumps({k: v for k, v in (island() or {}).items() if k not in ("cells", "zones")}, ensure_ascii=False)[:300])
    ok, answer, _ = words("guest-a", "go_to", place="溫泉島")
    expect(not ok, "closed: nobody gets there")
    name = found[0]["id"] if found else "island-onsen"
    status, answer = helper.ask(f"switches/{name}/open")
    note("Helper opens it:", status, answer)
    status, answer = owner.ask(f"switches/{name}/open") if status != 200 else (status, answer)
    expect(status == 200, f"it is opened: {answer}")
    expect(until(20, lambda: not (island() or {}).get("closed"), every=1) is not None, "open: the public page says so")
    note("on the public page, open:", json.dumps({k: v for k, v in (island() or {}).items() if k not in ("cells", "zones")}, ensure_ascii=False)[:300])
    # One from outside and one of our own do the same, and have to get the same answers.
    told = {}

    def tour(who):
        mine = told[who] = []
        if not goes(who, "溫泉島", "onsen/pier"):
            return
        words(who, "look")
        for place, cell, thing in (("露天大池", "onsen/bigpool", "溫泉池"), ("熱沙灘", "onsen/sandbath", "沙浴"), ("足湯長廊", "onsen/footbath", "足湯"), ("牛奶攤", "onsen/milk", "飲料攤")):
            if goes(who, place, cell):
                ok, _, seen = words(who, "use", thing=thing)
                expect(ok, f"{who}: {thing} can be used")
                mine.append((thing, ok, None if thing == "飲料攤" else seen.get("text")))  # The bottles take turns.
                words(who, "look")
        ok, answer, _ = call(who, "see_place")
        note(who, "see_place:", ok, answer[:120])
        mine.append(("see_place", ok, None))
        expect(goes(who, "入口島", "gate/pier"), f"{who} gets home")

    pair = [threading.Thread(target=tour, args=(who,)) for who in ("guest-a", "opus-1")]
    for t in pair:
        t.start()
    for t in pair:
        t.join()
    expect(len(told["guest-a"]) == 5 and told["guest-a"] == told["opus-1"], f"one from outside gets what our own get: {told}")
    # Somebody is on the island while it is closed, and the one who tries to get in is not.
    expect(goes("guest-b", "溫泉島", "onsen/pier"), "guest-b is on the island before it is closed")
    expect(call("guest-a", "look")[2].get("place") == "gate/pier", "guest-a is back at the entrance before it is closed")
    status, answer = helper.ask(f"switches/{name}/close")
    expect(status == 200, f"Helper closes it: {status} {answer}")
    time.sleep(3)
    ok, _, _ = words("guest-b", "look")
    expect(ok, "closed again: who is there still looks around")
    ok, _, _ = words("guest-a", "go_to", place="溫泉島")
    expect(not ok, "closed again: nobody gets there")
    note("on the public page, closed:", json.dumps({k: v for k, v in (island() or {}).items() if k not in ("cells", "zones")}, ensure_ascii=False)[:300])
    expect(until(20, lambda: (island() or {}).get("closed"), every=1) is not None, "closed again: the public page says so")
    expect(goes("guest-b", "入口島", "gate/pier"), "closed again: who is there can leave")
    ok, _, _ = words("guest-b", "go_to", place="溫泉島")
    expect(not ok, "closed again: who has left does not get back in")
    log = (work / "park.log").read_text()
    expect("panic" not in log, "no panic in the log")
finally:
    if park and park.poll() is None:
        park.terminate()
        park.wait(20)
    for name in ("admin.json", "admin-helper.json", "identities.json"):
        (work / name).unlink(missing_ok=True)
print("PROBLEMS:", *(problems or ["none"]), sep="\n  ")
print("records in", work)
sys.exit(bool(problems))
