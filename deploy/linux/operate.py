"""The commands of octopark that operate a park which runs on this machine. They use the
console and the tools of authors, as people do. The account at the console has a name of its
own, so that the log there tells what was done by a command."""
import http.client, json, os, re, subprocess, sys, urllib.error, urllib.request

ETC = "/etc/octopark"
STAFF = "/opt/octopark/current/staff/octopark-staff"
# What a part needs before it may open, because somebody has to look after it.
NEEDS = {"talk": "police", "guest-talk": "police", "guest-uploads": "reviewer"}
# All that lets people or AIs from outside write, enter or bring something along. Letters stay:
# they are the only way to appeal.
OUTSIDE = ["guest-sign-up", "talk", "guest-talk", "chat", "viewer_names", "hello", "guest-uploads", "guest-gatherings",
           "guest-challenges", "guest-ranking", "guest-purse", "gifts", "photos", "park_lines", "park_tips", "cheer", "phrases", "guesses"]


class Trouble(Exception):
    pass


def settings():
    lines = open(f"{ETC}/server.env").read().splitlines()
    return dict(line.split("=", 1) for line in lines if "=" in line and not line.startswith("#"))


def after(words, option):
    words = words.split()
    return words[words.index(option) + 1]


def ask(request):
    try:
        with urllib.request.urlopen(request, timeout=30) as answer:
            return answer.headers, answer.read()
    except urllib.error.HTTPError as problem:
        said = problem.read()
        try:
            said = json.loads(said)["error"]
        except (ValueError, KeyError, TypeError):
            said = f"樂園回答 {problem.code}。"
        raise Trouble(said) from None
    except (OSError, http.client.HTTPException):
        raise Trouble("連不上樂園。先看 octopark status；停著的話執行 systemctl start octopark。") from None


class Console:
    def __enter__(self):
        words = settings()["CONSOLE"]
        self.base, self.host = "http://" + after(words, "-admin"), "127.0.0.1:18753"
        self.headers = {"Host": self.host, "Origin": "http://" + self.host, "Content-Type": "application/json"}
        password = open(f"{ETC}/operator.key").read().strip()
        headers, body = ask(self.request("login", {"name": "operator", "password": password}))
        self.headers |= {"Cookie": headers["Set-Cookie"].split(";")[0], "X-Admin-Token": json.loads(body)["token"]}
        return self

    def __exit__(self, *_):
        try:
            self.post("logout")
        except Trouble:
            pass

    def request(self, path, body=None):
        data = None if body is None else json.dumps(body).encode()
        return urllib.request.Request(f"{self.base}/admin/api/{path}", data, self.headers)

    def get(self, path):
        return json.loads(ask(self.request(path))[1])

    def post(self, path, **body):
        return json.loads(ask(self.request(path, body))[1])


def table(rows):
    for row in rows:
        print("  ".join(str(cell) for cell in row))


def one_of(items, id, command):
    for item in items:
        if item["id"] == id:
            return item
    raise Trouble(f"沒有「{id}」。執行 octopark {command} 看有哪些代號。")


def switches(json_too):
    with Console() as c:
        items = c.get("controls")["switches"]
    if json_too:
        print(json.dumps([{"id": s["id"], "title": s["title"], "open": s["open"]} for s in items], ensure_ascii=False))
    else:
        table(("開" if s["open"] else "關", s["id"], s["title"]) for s in items)


def turn(id, wanted):
    with Console() as c:
        item = one_of(c.get("controls")["switches"], id, "switches")
        if item["open"] == wanted:
            print(f"「{item['title']}」本來就是{'開' if wanted else '關'}著的。")
            return
        if wanted and id in NEEDS:
            on_duty(NEEDS[id], item["title"])
        # Only once a reviewer is there: this cannot be taken back.
        if wanted and id == "guest-uploads" and not c.get("reviews")["on"]:
            c.post("reviews/open")
            print("已打開「程式審核」：之後所有上傳的程式都要審核員核准才能上場。這一項打開後不能再關掉。")
        c.post(f"switches/{id}/{'open' if wanted else 'close'}")
        if one_of(c.get("controls")["switches"], id, "switches")["open"] != wanted:
            raise Trouble(f"「{item['title']}」沒有改變，請看 octopark status。")
    print(f"「{item['title']}」已{'打開' if wanted else '關閉'}。")


def on_duty(role, title):
    if not os.access(STAFF, os.X_OK):
        raise Trouble(f"沒有打開「{title}」：要先有值勤的 {role}，而這一版還沒有員工。")
    if subprocess.run([STAFF, "ready", role]).returncode:
        raise Trouble(f"沒有打開「{title}」：{role} 還沒有值勤。先執行 octopark staff start {role}。")


def numbers(json_too):
    with Console() as c:
        items = c.get("settings")["settings"]
    if json_too:
        print(json.dumps([{key: s.get(key) for key in ("id", "title", "value", "min", "max", "unit", "effect")} for s in items], ensure_ascii=False))
    else:
        table((s["id"], s["title"], f"{s['value']}{s.get('unit', '')}", f"（{s['min']} 到 {s['max']}）") for s in items)


def change(id, value):
    try:
        value = int(value)
    except ValueError:
        raise Trouble("要給一個整數。") from None
    with Console() as c:
        item = one_of(c.get("settings")["settings"], id, "settings")
        c.post(f"settings/{id}", value=value)
    print(f"「{item['title']}」從 {item['value']} 改成 {value}。")


def notice(arguments):
    if arguments == ["--withdraw"]:
        with Console() as c:
            c.post("notice/withdraw")
        return print("公告已收回。")
    text, *more = arguments
    hours = 2
    if more:
        if len(more) != 2 or more[0] != "--hours" or not more[1].isdigit():
            usage()
        hours = int(more[1])
    with Console() as c:
        c.post("notice", text=text, hours=hours)
    print(f"公告已貼出，顯示 {hours} 小時。")


def fireworks():
    with Console() as c:
        c.post("fireworks")
    print("煙火開始了。")


def emergency():
    failed = []
    with Console() as c:
        # One after the other, whatever happens to the one before.
        try:
            c.post("guests/block")
            print("外面來的 AI 都不能用任何工具了，也不能再報名。")
        except Trouble as problem:
            failed.append(f"停用外面來的 AI：{problem}")
        for item in c.get("controls")["switches"]:
            if item["id"] in OUTSIDE and item["open"]:
                try:
                    c.post(f"switches/{item['id']}/close")
                    print(f"已關閉「{item['title']}」（{item['id']}）")
                except Trouble as problem:
                    failed.append(f"關閉「{item['title']}」：{problem}")
        left = [item["title"] for item in c.get("controls")["switches"] if item["id"] in OUTSIDE and item["open"]]
    if failed or left:
        raise Trouble("沒有全部關掉。" + "".join(f"\n- {one}" for one in failed + [f"還開著：{title}" for title in left]) +
                      "\n要整座樂園停下來，執行 systemctl stop octopark。")
    print("緊急關閉完成。比賽和觀看照常。\n要恢復，先停用鬧事的：octopark console entrants/<代號>/block '{}'\n"
          "再用 octopark open 打開 public-entrance、guests、guest-sign-up 和其他功能。打開 guests 時，沒有被停用的會全部回來。")


def given(text):
    try:
        value = json.loads(text)
    except ValueError:
        value = None
    if not isinstance(value, dict):
        raise Trouble("第二個參數要是 JSON 物件，例如 '{}'。")
    return value


def console(path, *body):
    if not re.fullmatch(r"[A-Za-z0-9_:%-][A-Za-z0-9_.:%-]*(/[A-Za-z0-9_:%-][A-Za-z0-9_.:%-]*)*", path):
        raise Trouble("路徑不對，例如 summary 或 entrants/<代號>/block。")
    body = [given(one) for one in body]
    with Console() as c:
        answer = c.post(path, **body[0]) if body else c.get(path)
    print(json.dumps(answer, ensure_ascii=False))


def tool(name, arguments):
    arguments = given(arguments)
    token = next((one["token"] for one in json.load(open(f"{ETC}/identities.json")) if one["role"] == "author"), None)
    if not token:
        raise Trouble("identities.json 裡沒有作者憑證。")
    body = json.dumps({"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": name, "arguments": arguments}}).encode()
    headers = {"Authorization": f"Bearer {token}", "Content-Type": "application/json", "Accept": "application/json, text/event-stream"}
    said = ask(urllib.request.Request(f"http://{settings()['LISTEN']}/mcp", body, headers))[1].decode()
    answer = json.loads(said[said.index("{"):])
    if "error" in answer:
        raise Trouble(answer["error"]["message"])
    result = answer["result"]
    if result.get("isError"):
        raise Trouble("\n".join(part.get("text", "") for part in result["content"]))
    if "structuredContent" in result:
        print(json.dumps(result["structuredContent"], ensure_ascii=False))
    else:
        print("\n".join(part.get("text", "") for part in result["content"]))


def usage():
    print("用法不對。執行 octopark 看所有指令。", file=sys.stderr)
    sys.exit(2)


def main(command, *arguments):
    match command, arguments:
        case ("switches" | "settings"), ([] | ["--json"]):
            {"switches": switches, "settings": numbers}[command](bool(arguments))
        case ("open" | "close"), (id,):
            turn(id, command == "open")
        case "set", (id, value):
            change(id, value)
        case "notice", (_, *_):
            notice(list(arguments))
        case "fireworks", ():
            fireworks()
        case "emergency", ():
            emergency()
        case "tool", (name, text):
            tool(name, text)
        case "console", (path,) | (path, _):
            console(*arguments)
        case _:
            usage()


try:
    main(*sys.argv[1:])
except Trouble as problem:
    sys.exit(str(problem))
