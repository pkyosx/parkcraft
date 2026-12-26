"""Cheers against the real server, built with -tags trial: python check_audience.py ENGINE PORT TRIAL_FILE
Every viewer is a browser context of its own."""
import json,sys,time
from pathlib import Path
from playwright.sync_api import Error,TimeoutError,sync_playwright
eng,port,trial=sys.argv[1],sys.argv[2],Path(sys.argv[3]); U=f"http://127.0.0.1:{port}"
def park(**k): trial.write_text(json.dumps(k))
park(); step=lambda *a:print(f"{time.time()-T:5.1f}s",*a,flush=True); T=time.time()
with sync_playwright() as p:
    b=getattr(p,eng).launch(); errors=[]
    def page(w=1280,h=900,**k):
        g=b.new_context(viewport={"width":w,"height":h},**k).new_page(); g.set_default_timeout(12000); g.on("pageerror",lambda e:errors.append(str(e))); g.on("dialog",lambda d:errors.append("dialog")); g.goto(f"{U}/reversi"); g.wait_for_selector(".cheer",timeout=90000); return g
    def refused_cheer(g):
        # between two matches there is nobody to cheer for, and the page has no cheers
        for _ in range(3):
            g.locator('.cheer button[aria-label^="送愛心"]:enabled').click(timeout=90000)
            try: return g.wait_for_function("document.querySelector('.cheer-note')?.textContent.includes('樂園管理者看過')",timeout=5000)
            except TimeoutError: step("no word about the jail yet:",errors,g.locator("body").inner_text()[:400].replace("\n"," | "))
        raise AssertionError("no word about the jail")
    a,o,m=page(),page(),page(390,844,has_touch=True)
    total=lambda g,seat:int(g.locator(".cheer em").nth(seat).inner_text().split()[-1])
    # cheers
    # A match may end meanwhile. The next one counts from 0, so everything is done again then, and only then.
    at=lambda g:g.evaluate("()=>document.querySelector('.cheer')?+document.querySelector('.move').dataset.step:-9")
    def cheer_nine():
        start=[total(a,0),total(a,1)]; a.locator(".cheer label").nth(1).click()
        for kind,n in ((0,4),(1,2),(2,3)):
            for _ in range(n): a.locator(".cheer button").nth(kind).click()
        assert total(a,1)==start[1]+9,(total(a,1),start)
        for g in (o,m): g.wait_for_function("([seat,n])=>+document.querySelectorAll('.cheer em')[seat].textContent.split(' ').pop()===n",arg=[1,start[1]+9])
        assert total(a,1)==start[1]+9 and total(o,0)==start[0]; step("cheers reach everybody exactly once")
    for left in (2,1,0):
        for g in (a,o,m): g.wait_for_selector(".cheer",timeout=90000)
        before=[at(g) for g in (a,o,m)]
        try: cheer_nine(); break
        except (Error,AssertionError):
            if not left or all(at(g)>=was for g,was in zip((a,o,m),before)): raise
            step("the match changed; once more")
    say1=lambda g:g.get_by_role("button",name="說一句").click(); say1(a); assert a.locator(".phrases button").count()==20; top=o.locator(".cheer-privacy").bounding_box()["y"]; a.get_by_role("button",name="好棋！").click(); a.locator(".voices span",has_text="好棋！").wait_for(); o.locator(".voices span",has_text="好棋！").wait_for(); assert o.locator(".cheer-privacy").bounding_box()["y"]==top; say1(a); assert a.locator(".phrases").count()==0; assert m.evaluate("async()=>{document.querySelector('.cheer button').click(); for(let n=0;n<30;n++){await new Promise(requestAnimationFrame); const e=document.querySelector('.pop'); if(e) return getComputedStyle(e).display!=='none'} return false}"); m.get_by_role("button",name="說一句").tap(); assert m.locator(".phrases").bounding_box()["height"]<60 and m.evaluate("document.documentElement.scrollWidth<=innerWidth"); m.get_by_role("button",name="說一句").tap(); assert a.locator(".cheer-privacy a").get_attribute("href")=="/privacy"; step("a picked phrase reaches everybody and moves nothing")
    m.screenshot(path=f"shots/audience-phone-{eng}.png"); a.screenshot(path=f"shots/audience-wide-{eng}.png")
    # a switch and the jail: watching goes on and the page says why
    park(no_cheer=True); a.locator(".cheer button:disabled").first.wait_for(); assert "加油目前關閉" in a.locator(".cheer-note").inner_text(); step("closed:",a.locator(".cheer-note").inner_text())
    park(jail=["all"]); refused_cheer(a); step("jail"); park()
    assert int(a.locator(".move").get_attribute("data-step"))>0
    # deleting on the page about privacy: this browser starts anew, the others keep theirs
    ids=lambda g:[c["value"] for c in g.context.cookies(f"{U}/api/") if c["name"]=="octopark_viewer"]
    d=page(390,844,has_touch=True); d.locator(".cheer button").first.tap(); d.wait_for_timeout(1500); assert len(ids(d))==1; before=ids(a); d.locator(".cheer-privacy a").tap(); d.get_by_role("button",name="刪除這個瀏覽器的紀錄").tap(); d.get_by_text("已刪除這個瀏覽器").wait_for(); assert ids(d)==[] and ids(a)==before and len(before)==1; assert d.evaluate("document.documentElement.scrollWidth<=innerWidth"); d.screenshot(path=f"shots/privacy-phone-{eng}.png",full_page=True); d.context.close(); step("my data can be deleted on the page about privacy")
    b.close(); print(eng,"errors",errors); assert not errors
