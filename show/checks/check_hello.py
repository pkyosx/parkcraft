"""Sentences for a resident on the grid page or the front page: python check_hello.py ENGINE PORT grid|front
Needs the real server with at least one resident awake in sight. The answers about sentences are made up here, so nothing reaches an AI. Screenshots go to shots/."""
import json,sys
from pathlib import Path
from urllib.parse import parse_qs,urlparse
from playwright.sync_api import sync_playwright
eng,port,page=sys.argv[1:4]; U=f"http://127.0.0.1:{port}/"+{"grid":"grid","front":"island/gate"}[page]; bad=[]; Path("shots").mkdir(exist_ok=True)
GROUPS=[{"title":"打招呼","sentences":[{"id":"hi","text":"你好！"},{"id":"how","text":"嗨，今天過得好嗎？"}]},{"title":"說說感受","sentences":[{"id":"sit","text":"坐下來休息一下，好像很舒服～"}]}]
CARD,NAME=(".person",".person h2") if page=="grid" else (".world > aside",".picked")
AWAKE="window.grid?.zones.some(({people})=>people.some(({asleep,test})=>!asleep&&!test))" if page=="grid" else "[...window.park?.data.people.get('gate/1')?.values()??[]].some(({asleep,test})=>!asleep&&!test)"
CHOOSE="()=>{const one=grid.zones.flatMap(({people})=>people).find(({asleep,test})=>!asleep&&!test); grid.choose(one.id,true)}" if page=="grid" else "()=>{const one=[...park.data.people.get('gate/1').values()].find(({asleep,test})=>!asleep&&!test); park.go({island:'gate',zone:1,cell:one.track.at(-1).cell}); park.chosen=one.id; park.told()}"
def ok(name,good,seen=""):
    print("ok  " if good else "FAIL",name,seen); good or bad.append(name)
with sync_playwright() as p:
    b=getattr(p,eng).launch()
    for size,w,h in (("wide",1280,900),("phone",390,664)):
        state={"open":True,"why":None,"said":"waiting","refuse":None}; sent=[]
        def answer(route):
            req=route.request
            if req.method=="POST":
                sent.append(json.loads(req.post_data))
                if state["refuse"]: return route.fulfill(status=429,json={"error":"x","code":"slow","text":state["refuse"]})
                return route.fulfill(json={"ticket":f"boot-{len(sent)}-hi"})
            view={"open":state["open"],"groups":[] if state["why"] or not state["open"] else GROUPS}
            if state["why"]: view["why"]=state["why"]
            if parse_qs(urlparse(req.url).query).get("ticket"): view["said"]=state["said"]
            route.fulfill(json=view)
        g=b.new_context(viewport={"width":w,"height":h},has_touch=size=="phone").new_page(); g.set_default_timeout(15000); g.on("pageerror",lambda e:bad.append(str(e)))
        g.route("**/api/hello/*",answer); g.route("**/api/hello/*?*",answer); g.goto(U)
        g.wait_for_function(AWAKE)
        card=g.locator(".hello"); status=card.get_by_role("status"); g.evaluate(CHOOSE); opener=g.locator(".more-parts button",has_text="打招呼"); opener.wait_for(); ok(f"{size} is folded at first",card.count()==0 and opener.get_attribute("aria-expanded")=="false"); opener.click(); card.wait_for()
        ok(f"{size} says that there may be no answer",card.get_by_text("不一定會回答").count()==1)
        card.locator("summary",has_text="打招呼").click(); button=card.get_by_role("button",name="你好！"); button.wait_for()
        box=g.locator(CARD).bounding_box(); ok(f"{size} the card stays on the screen",box["x"]>=0 and box["y"]>=0 and box["x"]+box["width"]<=w and box["y"]+box["height"]<=h,box)
        ok(f"{size} nothing scrolls sideways",g.evaluate("()=>document.documentElement.scrollWidth<=innerWidth&&[...document.querySelectorAll('.person,.world > aside,.more,.more *')].every(e=>e.scrollWidth<=e.clientWidth+1||getComputedStyle(e).display==='inline')"))
        ok(f"{size} is big enough to touch",button.bounding_box()["height"]>=44); g.screenshot(path=f"shots/hello-{page}-{size}-{eng}.png")
        button.tap() if size=="phone" else button.click()
        status.get_by_text("已經告訴牠了").wait_for(); ok(f"{size} sends the number of the sentence only",sent==[{"sentence":"hi"}],sent)
        state["said"]="heard"; status.get_by_text("牠聽到了").wait_for(); ok(f"{size} tells when it was heard",True)
        g.wait_for_timeout(5500); ok(f"{size} still says that there may be no answer",status.get_by_text("牠聽到了").count()==1 and card.get_by_text("不一定會回答").count()==1)
        state["refuse"]="太快了，請等 9 秒再試。"; button.click(); status.get_by_text("太快了，請等 9 秒再試。").wait_for(); ok(f"{size} tells why it was refused",True)
        state["refuse"]=None; state["said"]="lost"; before=len(sent)
        second=card.locator("summary",has_text="說說感受"); second.focus(); g.keyboard.press("Enter"); last=card.get_by_role("button",name="坐下來休息一下"); last.wait_for(); last.focus(); g.keyboard.press("Enter")
        status.get_by_text("這句沒有送到").wait_for(); ok(f"{size} works with the keyboard, and tells what was lost",len(sent)==before+1 and sent[-1]=={"sentence":"sit"},sent)
        state["why"]="今天的問候已經很多了，台灣時間 0 點以後再來跟牠打招呼吧。"; card.get_by_text(state["why"]).wait_for(); ok(f"{size} explains a limit and offers nothing",card.locator("button").count()==0)
        state["why"]=None; state["open"]=False; card.wait_for(state="detached"); ok(f"{size} is gone once it is closed",g.locator(NAME).count()==1 and opener.count()==0)
        g.context.close()
    b.close()
print("bad",bad); sys.exit(bool(bad))
