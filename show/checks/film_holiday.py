"""Films the islands and the postcards in a try-out park. usage: film_holiday.py <test binary> <output folder>
Runs in the shots job of CI; start it through the shared queue when on a Mac."""
import os, subprocess, sys, time
from concurrent.futures import ThreadPoolExecutor
from playwright.sync_api import sync_playwright

binary, out = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
root = os.path.abspath(os.path.join(os.path.dirname(__file__), "../.."))
os.makedirs(out, exist_ok=True)
SIZES = {"desktop": (1280, 720), "phone": (390, 844)}
# name, port, time in the park, extra settings, page, whether to take a picture every 5 seconds, seconds to film
SCENES = [
    ("touch-day", 18871, "14:00", {"OCTOPARK_VISIT_TOUCH": "lighthouse/meadow"}, "/island/lighthouse/meadow", True, 80),
    ("touch-snow", 18872, "20:00", {"OCTOPARK_VISIT_TOUCH": "snow/snowmen", "OCTOPARK_VISIT_SNOW": "1"}, "/island/snow/snowmen", True, 80),
    ("story", 18873, "19:29", {}, "/postcards", False, 25),
    ("snowman", 18874, "12:59", {}, "/postcards", False, 25),
    ("snow", 18875, "12:59", {"OCTOPARK_VISIT_SNOW": "1"}, "/postcards", False, 25),
    ("sunset", 18876, "17:38", {}, "/postcards", False, 25),
]

def film(scene):
    name, port, at, extra, page_at, often, span = scene
    log = open(f"{out}/{name}.log", "w")
    park = subprocess.Popen([binary, "-test.run", "HolidayVisit", "-test.timeout", "0", "-test.v"], cwd=root, stdout=log, stderr=subprocess.STDOUT,
                            env={**os.environ, "OCTOPARK_VISIT": f"127.0.0.1:{port}", "OCTOPARK_VISIT_TIME": at, **extra})
    said = []
    try:
        time.sleep(5 if often else 60)
        with sync_playwright() as p:
            browser = p.chromium.launch(channel="chrome")
            for size, (w, h) in SIZES.items():
                context = browser.new_context(viewport={"width": w, "height": h}, record_video_dir=f"{out}/raw", record_video_size={"width": w, "height": h}, locale="zh-TW")
                page = context.new_page()
                page.on("pageerror", lambda e: said.append(f"{size}: {e}"))
                page.on("console", lambda m: said.append(f"{size}: {m.text}") if m.type == "error" else None)
                page.goto(f"http://127.0.0.1:{port}{page_at}")
                for shot in range(span // 5):
                    time.sleep(5)
                    if often or shot == 1:
                        page.screenshot(path=f"{out}/{name}-{size}-{shot:02d}.png", full_page=not often)
                over = page.evaluate("document.documentElement.scrollWidth - innerWidth")
                if over > 0: said.append(f"{size}: {over} px too wide")
                video = page.video
                context.close()
                os.replace(video.path(), f"{out}/{name}-{size}.webm")
            browser.close()
    except Exception as problem:
        said.append(f"stopped: {str(problem)[:400]}")
    finally:
        park.kill()
    return name, said

failed = False
with ThreadPoolExecutor(3) as pool:
    for name, said in pool.map(film, [s for s in SCENES if not os.environ.get("ONLY") or s[0] in os.environ["ONLY"].split(",")]):
        print(name, said or "ok", flush=True)
        failed = failed or bool(said)
sys.exit(failed)
