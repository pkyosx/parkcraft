"""Story and guess around the change from one match to the next: python check_panels.py ENGINE NAME (short steps)."""
import glob,json,os,sys,time
from playwright.sync_api import sync_playwright
eng,name=sys.argv[1:3]; bad=0
def want(ok,what):
    global bad; bad+=not ok; print("ok " if ok else "BAD",what)
with sync_playwright() as p:
    o={"executable_path":glob.glob(os.path.expanduser("~/Library/Caches/ms-playwright/chromium-1260/**/MacOS/*"),recursive=True)[0]} if eng=="chromium" else {}
    b=getattr(p,eng).launch(**o); size=dict(width=1280,height=1000); c=b.new_context(viewport=size,extra_http_headers={"X-Test-Viewer":"a"},record_video_dir="rec",record_video_size=size); d=c.new_page(); m=b.new_context(viewport=dict(width=390,height=844),extra_http_headers={"X-Test-Viewer":"b"},reduced_motion="reduce").new_page()
    for g in(d,m): g.on("pageerror",lambda e:want(False,str(e))); g.goto("http://127.0.0.1:"+__import__("os").environ["PORT"]+"/reversi"); g.wait_for_selector(".guess button",timeout=20000)
    show=d.evaluate("fetch('/api/live').then(r=>r.json()).then(l=>l.schedule[0].show)"); names=d.locator(".guess button").all_inner_texts()
    d.locator(".guess button").nth(1).click(); d.wait_for_timeout(300); d.locator(".guess button").nth(0).click(); d.wait_for_timeout(400); want(d.locator(".guess [aria-pressed=true]").all_inner_texts()==names[:1],"a guess can be changed before the start"); m.locator(".guess button").nth(1).click(); m.wait_for_timeout(400)
    d.locator(".panels").screenshot(path=f"shots/{name}-before.png"); m.locator(".panels").screenshot(path=f"shots/{name}-before-phone.png"); want(m.evaluate("document.documentElement.scrollWidth-innerWidth")==0,"no sideways scrolling")
    d.wait_for_selector(f".guess h2:has-text('你猜{names[0]}會贏')",timeout=100000); d.wait_for_timeout(1500); first=d.locator(".panels > .guess").first; text=first.inner_text(); print("  ",text.replace("\n"," | ")); want("1 位" in text and first.locator("button").count()==0,"closed after the start, with the numbers"); story=d.locator(".story").inner_text(); print("  ",story.replace("\n"," | ")); d.locator(".panels").screenshot(path=f"shots/{name}-during.png")
    code=d.evaluate("s=>fetch('/api/guess/'+s,{method:'POST',headers:{'Content-Type':'application/json'},body:'{\"seat\":2}'}).then(r=>r.status)",show); want(code==409,"the server refuses a late guess")
    # One look at everything at once: the page may go on to the next match at any moment.
    A="s=>{const w=document.querySelector('.watch');if(w?.dataset.show!==s)return null;const g=[...w.querySelectorAll('.guess')].find(e=>/^你猜/.test(e.innerText));return{guess:g?.innerText??'',story:w.querySelector('.story')?.innerText??'',line:w.querySelector('.bubble')?.textContent??''}}"
    end=time.time()+45; early=0; told=""; final=""
    while time.time()<end:
        r=d.evaluate(A,show)
        if r is None: break
        over=any(x in r["line"] for x in("獲勝","贏了","贏下","平手","並列第一","自己變成 0 分","一張都沒漏","牠 0 分")); told_now=any(x in r["guess"] for x in("猜對了","沒猜中","你有")); early+=told_now and not over; early+=r["story"]!=story
        if told_now: told=r["guess"]
        if "你有" in r["guess"] and not final: final=r["guess"]; d.screenshot(path=f"shots/{name}-after.png")
        d.wait_for_timeout(60)
    print("  ",told.replace("\n"," | ")); want(early==0,"nothing told before the last move was seen"); want("猜過 1 場" in told and("猜對了" in told or "沒猜中" in told),"result and points at the end")
    v=d.video.path(); c.close(); json.dump({"desktop":str(v)},open(f"rec/{name}.json","w"))
print("problems",bad)
