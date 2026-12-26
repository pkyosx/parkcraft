"""The commands of octopark that change its settings: site, quiz and publish. Each checks first,
then writes, starts the park again and puts the old settings back if it does not come up.

  configure.py check-name <name>     what install.sh asks before it installs anything"""
import grp, ipaddress, json, os, re, secrets, socket, subprocess, sys, threading, time, unicodedata, urllib.parse

ETC = "/etc/octopark"
SERVER, SITE, QUIZ = f"{ETC}/server.env", f"{ETC}/site.env", f"{ETC}/quiz.json"
PUBLIC_PORT = 18744
OURS = ("八爪樂園", "octopark", "parkcraft")
# An address for documentation: no caller has it.
FORGED = "203.0.113.77"


class Trouble(Exception):
    pass


def usage(text):
    print(f"用法：{text}", file=sys.stderr)
    sys.exit(2)


def read(path):
    try:
        with open(path, "rb") as file:
            return file.read()
    except FileNotFoundError:
        return None


def write(path, data, mode=0o644, group=0):
    with open(path + ".new", "wb") as file:
        os.fchmod(file.fileno(), 0o600)
        file.write(data)
        os.fchown(file.fileno(), 0, group)
        os.fchmod(file.fileno(), mode)
        os.fsync(file.fileno())
    os.rename(path + ".new", path)


def values(path):
    lines = (read(path) or b"").decode().splitlines()
    return {key: value.strip('"') for key, _, value in (line.partition("=") for line in lines if "=" in line and not line.startswith("#"))}


def with_values(path, changes):
    """The file with some lines changed. All others stay as they are."""
    lines, left = (read(path) or b"").decode().splitlines(), dict(changes)
    for n, line in enumerate(lines):
        key = line.partition("=")[0]
        if key in left:
            lines[n] = f"{key}={left.pop(key)}"
    return "\n".join(lines + [f"{key}={value}" for key, value in left.items()] + [""]).encode()


def running():
    return subprocess.run(["systemctl", "is-active", "--quiet", "octopark.service"]).returncode == 0


def comes_up():
    listen = values(SERVER)["LISTEN"]
    for _ in range(20):
        time.sleep(1)
        if running() and status(f"http://{listen}/") == "200":
            return True
    return False


def restart():
    subprocess.run(["systemctl", "reset-failed", "octopark.service"], stderr=subprocess.DEVNULL)
    return subprocess.run(["systemctl", "restart", "octopark.service"]).returncode == 0 and comes_up()


def apply(files):
    """files: path -> (content, mode, group). Whoever has stopped the park wants it to stay off."""
    before = {path: (read(path), os.stat(path) if os.path.exists(path) else None) for path in files}
    if all(before[path][0] == content for path, (content, *_) in files.items()):
        return print("設定本來就是這樣，沒有改變。")
    for path, (content, mode, group) in files.items():
        write(path, content, mode, group)
    if not running():
        return print("設定已寫入。樂園現在停著，下次啟動時生效。")
    if restart():
        return print("設定已生效，樂園已重新啟動。")
    for path, (content, was) in before.items():
        if was is None:
            os.unlink(path)
        else:
            write(path, content, was.st_mode & 0o777, was.st_gid)
    if restart():
        raise Trouble("用新的設定起不來，已經換回原本的設定，樂園照常在跑。原因看 journalctl -u octopark -n 50。")
    raise Trouble("用新的設定起不來，換回原本的設定也起不來，樂園停著。請看 journalctl -u octopark -n 50。")


def good_name(name):
    inner = lambda c: unicodedata.category(c)[0] in "LN"
    if not 1 <= len(name) <= 20 or not all(inner(c) or c in " ・" for c in name) or not (inner(name[0]) and inner(name[-1])):
        raise Trouble("站名最多 20 個字，只能有文字、數字、空格和「・」，頭尾要是文字或數字。")
    plain = "".join(c for c in unicodedata.normalize("NFKC", name).casefold() if c.isalnum())
    if any(ours in plain for ours in OURS):
        raise Trouble("這是我們自己的站名，請取別的名字。")
    return name


def good_text(text):
    if len(text) > 100 or not text.isprintable() or '"' in text or "\\" in text:
        raise Trouble("經營者和聯絡方式最多 100 個字，不能有換行、雙引號或反斜線。")
    return text


def good_number(number):
    if not re.fullmatch(r"\+?[0-9][0-9-]{1,19}", number):
        raise Trouble("電話只能有數字和 -，最多 20 個字。")
    return number


def with_option(words, option, value):
    words = words.split()
    if option in words:
        words[words.index(option) + 1] = value
    else:
        words += [option, value]
    return " ".join(words)


def site(arguments):
    known = {"--name": ("SITE_NAME", good_name), "--operator": ("OPERATOR", good_text), "--contact": ("CONTACT", good_text),
             "--care-line": ("-care-line", good_number), "--care-emergency": ("-care-emergency", good_number)}
    if not arguments:
        now, extra = values(SITE), values(SERVER).get("EXTRA", "").split()
        for option, (key, _) in known.items():
            value = now.get(key, "") if key.isupper() else extra[extra.index(key) + 1] if key in extra else "沒有設定，用台灣的"
            print(f"{option:<17} {value or '沒有設定'}")
        return
    if len(arguments) % 2 or any(option not in known for option in arguments[::2]):
        usage("octopark site [--name <站名>] [--operator <經營者>] [--contact <聯絡方式>] [--care-line <號碼>] [--care-emergency <號碼>]")
    texts, extra, had = {}, values(SERVER).get("EXTRA", ""), False
    for option, value in zip(arguments[::2], arguments[1::2]):
        key, good = known[option]
        if key.isupper():
            texts[key] = f'"{good(value)}"'
        else:
            extra, had = with_option(extra, key, good(value)), True
    files = {}
    if texts:
        files[SITE] = (with_values(SITE, texts), 0o644, 0)
    if had:
        files[SERVER] = (with_values(SERVER, {"EXTRA": extra}), 0o644, 0)
    apply(files)


def good_bank(data):
    """The rules of the server, which only says that the file is wrong."""
    try:
        bank = json.loads(data)
    except ValueError as problem:
        raise Trouble(f"這個檔案不是 JSON：{problem}") from None
    if not isinstance(bank, list) or not all(isinstance(q, dict) for q in bank):
        raise Trouble("考題要是一個清單，每一題是一個物件。")
    wrong, ids = [], set()
    for n, q in enumerate(bank, 1):
        text = lambda value: isinstance(value, str) and value != ""
        missing = [key for key in ("id", "kind", "ask", "right", "hint") if not text(q.get(key))]
        others = q.get("wrong")
        if missing:
            wrong.append(f"第 {n} 題缺少 {'、'.join(missing)}")
        if not isinstance(others, list) or len(others) != 3 or not all(text(one) for one in others):
            wrong.append(f"第 {n} 題的 wrong 要剛好 3 個選項")
        elif q.get("right") in others:
            wrong.append(f"第 {n} 題的正確答案也出現在 wrong 裡")
        if text(q.get("id")) and q["id"] in ids:
            wrong.append(f"第 {n} 題的 id「{q['id']}」重複了")
        ids.add(q["id"] if text(q.get("id")) else None)
    if len(bank) < 15:
        wrong.append(f"只有 {len(bank)} 題，至少要 15 題")
    if len({q["kind"] for q in bank if isinstance(q.get("kind"), str)}) < 3:
        wrong.append("kind 至少要有 3 種")
    if wrong:
        raise Trouble("考題沒有放上去，舊的不動：" + "".join(f"\n- {one}" for one in wrong))
    return len(bank)


def quiz(arguments):
    if len(arguments) != 1 or arguments[0].startswith("-"):
        usage("octopark quiz <考題檔>")
    try:
        with open(arguments[0], "rb") as file:
            data = file.read(1 << 20)
    except OSError as problem:
        raise Trouble(f"讀不到這個檔案：{problem.strerror}") from None
    count = good_bank(data)
    apply({QUIZ: (data, 0o640, grp.getgrnam("octopark").gr_gid), SERVER: (with_values(SERVER, {"QUIZ": f"-quiz {QUIZ}"}), 0o644, 0)})
    print(f"題庫有 {count} 題。你手上的檔案有答案，用不到就刪掉。")


def status(url, *options):
    # Without rights: this one talks to the network.
    return subprocess.run(["setpriv", "--reuid", "nobody", "--regid", "nogroup", "--clear-groups", "--no-new-privs", "--inh-caps=-all",
                           "curl", "-s", "-o", "/dev/null", "-w", "%{http_code}", "--max-time", "20", *options, url],
                          stdout=subprocess.PIPE, text=True).stdout


class Listener(threading.Thread):
    """Reads what the proxy sends to the public port, as it arrives on this machine. The answer
    of the park would not tell which address it believes."""

    def __init__(self, mark):
        super().__init__(daemon=True)
        self.mark, self.streams, self.found, self.over = mark.encode(), {}, None, False
        self.line = socket.socket(socket.AF_PACKET, socket.SOCK_DGRAM, socket.htons(0x0800))
        self.line.bind(("lo", 0x0800))
        self.line.settimeout(0.5)

    def run(self):
        while not self.over and not self.found:
            try:
                packet, (_, _, kind, *_) = self.line.recvfrom(1 << 17)
            except TimeoutError:
                continue
            # On this interface every packet goes by twice.
            if kind == socket.PACKET_OUTGOING or len(packet) < 40 or packet[9] != socket.IPPROTO_TCP:
                continue
            segment = packet[(packet[0] & 15) * 4:int.from_bytes(packet[2:4]) or None]
            if int.from_bytes(segment[2:4]) != PUBLIC_PORT:
                continue
            caller = segment[:2]
            stream = self.streams[caller] = (self.streams.get(caller, b"") + segment[(segment[12] >> 4) * 4:])[-65536:]
            for request in stream.split(b"\r\n\r\n")[:-1]:
                if self.mark in request:
                    self.found = [(name.strip().lower(), value.strip()) for name, _, value in
                                  (line.partition(":") for line in request.decode("latin-1").split("\r\n") if ":" in line)]

    def heard(self):
        self.join(3)
        self.over = True
        return self.found


def name_in(address):
    at = urllib.parse.urlsplit(address)
    try:
        port = at.port
    except ValueError:
        port = 0
    if at.scheme != "https" or not re.fullmatch(r"[a-z0-9-]+(\.[a-z0-9-]+)+", at.hostname or "") or at.username or at.path.strip("/") or at.query or at.fragment or port not in (None, 443):
        raise Trouble("要給一個只有名稱的 https 網址，例如 https://park.example.com。")
    return at.hostname


def proxy_problems(name):
    mark = secrets.token_hex(12)
    listener = Listener(mark)
    listener.start()
    page = status(f"https://{name}/?check={mark}", "-H", f"X-Forwarded-For: {FORGED}", "-H", "X-Forwarded-Proto: http")
    headers = listener.heard()
    if page == "000":
        return [f"從這台機器連不上 https://{name}/。看看 DNS、憑證和代理有沒有在跑；有些路由器不讓家裡的機器連自己的公開網址"]
    if headers is None:
        return [f"代理沒有把這個網址交給 127.0.0.1:{PUBLIC_PORT}（回答 {page}）。不要接別的埠"]
    every = lambda wanted: [value for key, value in headers if key == wanted]
    problems = []
    if page != "200":
        problems.append(f"首頁回答 {page}，應該是 200")
    if (admin := status(f"https://{name}/admin/")) != "404":
        problems.append(f"/admin/ 回答 {admin}，應該是 404")
    if [host.lower().removesuffix(":443") for host in every("host")] != [name]:
        problems.append(f"代理沒有保留 Host，樂園收到的是 {', '.join(every('host')) or '空的'}")
    if every("x-forwarded-proto") != ["https"]:
        problems.append(f"X-Forwarded-Proto 要剛好一個 https，樂園收到的是 {', '.join(every('x-forwarded-proto')) or '空的'}")
    callers = every("x-forwarded-for")
    last = callers[0].split(",")[-1].strip() if len(callers) == 1 else ""
    try:
        ipaddress.ip_address(last)
    except ValueError:
        problems.append("X-Forwarded-For 要剛好一個，而且最後一個值是訪客的 IP")
    else:
        if last == FORGED:
            problems.append("X-Forwarded-For 最後一個值是訪客自己帶的，任何人都能冒充別的 IP。代理要把真正的來源加在最後，或整個換掉")
        else:
            print(f"樂園看到這次檢查來自 {last}。這應該是這台機器的 IP；從別的地方連進來的人如果也都是這個 IP，代理前面還有一層沒有交出訪客的 IP。")
    return problems


def publish(arguments):
    if arguments == ["--off"]:
        apply({SERVER: (with_values(SERVER, {"ADDRESSES": ""}), 0o644, 0)})
        return print("外面的 AI 進不來了。網頁要等你停掉代理，外面才看不到。")
    if len(arguments) != 1 or arguments[0].startswith("-"):
        usage("octopark publish <https 網址>，或 octopark publish --off")
    name = name_in(arguments[0])
    if not running():
        raise Trouble("樂園停著，沒辦法檢查。先執行 systemctl start octopark。")
    if problems := proxy_problems(name):
        raise Trouble("沒有公開，設定不動：" + "".join(f"\n- {one}" for one in problems))
    apply({SERVER: (with_values(SERVER, {"ADDRESSES": f"-public-urls https://{name}"}), 0o644, 0)})
    if (page := status(f"https://{name}/")) != "200":
        raise Trouble(f"設定寫好了，但 https://{name}/ 現在回答 {page}。請看代理的紀錄。")
    print(f"公開網址是 https://{name}/ 。請主人讀過 https://{name}/privacy ，確認經營者和聯絡方式。")


def main(command="", *arguments):
    match command:
        case "check-name" if len(arguments) == 1:
            good_name(arguments[0])
        case "site":
            site(arguments)
        case "quiz":
            quiz(arguments)
        case "publish":
            publish(list(arguments))
        case _:
            usage("octopark site、octopark quiz 或 octopark publish")


try:
    main(*sys.argv[1:])
except Trouble as problem:
    sys.exit(str(problem))
