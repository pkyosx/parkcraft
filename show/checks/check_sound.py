"""Sound: silent until the first tap, remembered, silent on a hidden page, and never ahead of the picture."""
import sys,time
from pathlib import Path
from playwright.sync_api import sync_playwright
eng,port,game=sys.argv[1:4]; U=f"http://127.0.0.1:{port}/{game}"
# Listens at the browser's own audio interface, so that the page needs no hooks for this check.
EARS="""(()=>{window.ears={contexts:[],starts:[],files:[],tunes:[],shown:{}};
(function look(){const m=document.querySelector('.move')?.dataset;if(m)ears.shown[m.step]=Math.max(ears.shown[m.step]??0,+m.frame);requestAnimationFrame(look)})();
const A=window.AudioContext;window.AudioContext=class extends A{constructor(...a){super(...a);ears.contexts.push(this)}};
const f=window.fetch;window.fetch=async(...a)=>{const r=await f(...a);const t=/tunes\\/(\\w+)-\\w+\\.mp3/.exec(r.url);if(t)ears.tunes.push(t[1]);const n=/sounds\\/(\\w+)\\.mp3/.exec(r.url);if(n){ears.files.push(n[1]);const b=r.arrayBuffer.bind(r);r.arrayBuffer=async()=>{const d=await b();d.sound=n[1];return d}}return r};
const d=BaseAudioContext.prototype.decodeAudioData;BaseAudioContext.prototype.decodeAudioData=async function(b,...a){const s=b.sound,r=await d.call(this,b,...a);r.sound=s;return r};
const s=AudioBufferSourceNode.prototype.start;AudioBufferSourceNode.prototype.start=function(at=0,...a){if(!this.buffer.sound)return s.call(this,at,...a);const m=document.querySelector('.move');ears.starts.push({sound:this.buffer.sound,rate:this.playbackRate.value,ahead:at-this.context.currentTime,step:m&&+m.dataset.step,frame:m&&+m.dataset.frame,said:document.querySelector('.bar p')?.textContent});return s.call(this,at,...a)};
window.hide=on=>{Object.defineProperty(document,'hidden',{configurable:true,get:()=>on});document.dispatchEvent(new Event('visibilitychange'))};
})()"""
LOOPS={"waves"}; MOMENTS={"corner","flips","lead","queen_out","queen","moon","moon_broken","moon_done"}
events=[]
def mark(e): return e  # The recorded matches carry the key moments that the server found.
def expected(e):
    """Sounds of a move, with the frame at which the picture shows their cause."""
    kind=(e.get("moment") or {}).get("kind"); out=[]
    if game=="reversi":
        if not (e.get("move") or {}).get("piece"): return out
        to=e["move"]["to"]; n=len(e.get("flipped") or []); turns=[17.5+k*min(4,16/max(1,n-1)) for k in range(n)]
        out=[("corner" if kind=="corner" else "disc",9)]+[("flip",t) for t in turns if n>2]
        if kind in ("flips","lead"): out.append((kind,turns[-1]+4.5))
    elif game=="ninetynine":
        now,was=e["position"]["total"],((e.get("before") or {}).get("position") or {}).get("total") or 0
        if e["action"]=="deal": return [("deal",0)]
        if e["action"]=="out": return [("gasp",10),("bonk",40),("munch",78)]
        out=[("card",0)]+([("limit",18)] if now==99 and was<99 else [("relief",18)] if was>=90 and now<80 else [("count",18)] if now>=80 and now>was else [])
    elif game=="armies":
        if e["action"]=="pick": return [("ting",0)]
        if not e.get("round"): return out
        held=((e.get("before") or {}).get("position") or {}).get("holders") or []; now=e["position"].get("holders") or []
        out=[("blub",48+3*n) for n in range(min(6,sum(h["amount"]>0 for h in e["round"]["hits"])))]+[("bubble",72+3*n) for n in range(min(6,len(e["round"]["popped"])))]
        if any(team and team!=(held+[None]*9)[n] for n,team in enumerate(now)): out.append(("flag",78))
        if (e.get("moment") or {}).get("close"): out=[(n,f/2) for n,f in out]
    elif game=="football":
        end=3*len(e.get("frames") or [])
        for i in e.get("incidents") or []:
            if i["type"] in ("goal","own_goal","empty_goal"): out.append(("cheer",end)); continue
            name=dict(shot="kick",**{"pass":"kick"},kick="kick",whiff="whoosh",bump="boing",post="clang",save="thud",tackle="thud",tackle_miss="thud",kickoff="whistle",half_time="whistle_long",full_time="whistle_long").get(i["type"])
            if name: out.append((name,3*i["tick"]))
            if i["type"]=="whiff": out.append(("laugh",end+15))
        out.sort(key=lambda x:x[1])
    elif e.get("action")=="deal": out=[("deal",0)]
    elif e.get("action")=="pass": out=[("give",0),("gather",20)] if e["position"]["phase"]=="playing" else []
    else:
        out=[("card",0)]
        if kind=="queen_out": out.append(("queen_out",10))
        if (e["position"].get("trick") or {}).get("winner"): at=24 if (e.get("moment") or {}).get("close") or not e["position"]["hearts_broken"] else 36; out.append(("gather",at)); out+=[(kind,at+13)] if kind else []
    return out
with sync_playwright() as p:
    b=getattr(p,eng).launch(args=["--autoplay-policy=user-gesture-required"] if eng=="chromium" else []); errors=[]
    def context(w,h,**k):
        c=b.new_context(viewport={"width":w,"height":h},**k); c.add_init_script(EARS); return c
    # WebKit words a request that a reload cut off as an access problem; everything here has one origin.
    def opened(c):
        g=c.new_page(); g.on("pageerror",lambda e:"due to access control checks" in str(e) or errors.append(str(e))); g.set_default_timeout(25000); g.goto(U); g.wait_for_selector(".stage"); return g
    ears=lambda g:g.evaluate("({n:ears.contexts.length,state:ears.contexts[0]?.state,starts:ears.starts,files:ears.files,shown:ears.shown})")
    # The page's own security policy forbids wait_for_function.
    def until(g,what,seconds=8):
        end=time.time()+seconds
        while not g.evaluate(what): assert time.time()<end,("never came true",what,ears(g)["state"]); g.wait_for_timeout(50)
    state=lambda g,want:until(g,f"ears.contexts[0]?.state==='{want}'")
    c=context(1280,900); g=opened(c); button=g.locator("button.sound")
    g.wait_for_timeout(1500); e=ears(g); assert e["n"]==0 and not e["files"] and button.get_attribute("aria-pressed")=="false"; print("silent at first: no audio, no sound files")
    seen={}
    g.on("response",lambda r:[seen.__setitem__(d["from"]+i,{**x,"before":d["events"][i-1] if i else seen.get(d["from"]-1)}) for d in [r.json()] for i,x in enumerate(d["events"])] if "/api/live/" in r.url and "/chat" not in r.url and r.ok else None)
    g.reload(); g.wait_for_selector(".stage"); button.click(); state(g,"running"); until(g,"ears.starts.length>2"); assert button.get_attribute("aria-pressed")=="true"; print("button turns it on")
    g.wait_for_timeout(26000); now=ears(g); shown={int(k):v for k,v in now["shown"].items()}; starts=[s for s in now["starts"] if s["sound"] not in LOOPS and s["rate"]!=1.5]  # 1.5 is the answer to the button itself
    checked,first,last=0,min(s["step"] for s in starts),max(s["step"] for s in starts); heard={}
    for s in starts:
        if s["sound"]=="finish": assert "剛播完" in s["said"],s; continue
        assert s["ahead"]<0.02,("scheduled ahead of the picture",s)
        want=sorted(f for n,f in expected(mark(dict(seen[s["step"]]))) if n==s["sound"]); nth=heard.get(s["step"],[]).count(s["sound"])
        assert nth<len(want),("not a sound of the move on screen",s,want)
        assert s["frame"]>=int(want[nth]),("before the picture",s,want); heard.setdefault(s["step"],[]).append(s["sound"]); checked+=1
    # A slow machine may go on to the next move before a picture was drawn; what was never shown is not heard.
    for step in range(first+1,last):
        want=expected(mark(dict(seen[step]))); drawn=shown.get(step,-1); must=[n for n,f in want if f<drawn]
        assert all(heard.get(step,[]).count(n)>=must.count(n) for n in must),("missing",step,heard.get(step),want,drawn)
    print(f"{checked} sounds over moves {first} to {last}: all belong to the move on screen, none early, none missing | key moments",sorted({s["sound"] for s in starts}&MOMENTS)); assert checked>8
    loops=sorted(s["sound"] for s in ears(g)["starts"] if s["sound"] in LOOPS); assert set(loops)==LOOPS,loops
    g.evaluate("hide(true)"); state(g,"suspended"); n=len(ears(g)["starts"]); g.wait_for_timeout(4000); assert len(ears(g)["starts"])==n; g.evaluate("hide(false)"); state(g,"running"); print("hidden page is silent, and goes on when it is back")
    g.get_by_role("button",name="暫停").click(); g.wait_for_timeout(300); match=lambda:[s for s in ears(g)["starts"] if s["sound"] not in LOOPS]; n=len(match()); g.wait_for_timeout(4000); assert len(match())==n; print("a paused match makes no sound")
    # Without this a browser that allows it goes on with the tune before a tap.
    g.evaluate("sessionStorage.clear()"); g.reload(); g.wait_for_selector(".stage"); g.wait_for_timeout(800); e=ears(g); assert button.get_attribute("aria-pressed")=="false" and "點一下放音樂" in button.inner_text() and e["n"]==0; g.locator("h1").click(); state(g,"running"); g.wait_for_timeout(200); assert button.get_attribute("aria-pressed")=="true"; g.evaluate("sessionStorage.clear()"); g.reload(); g.wait_for_selector(".stage"); button.click(); state(g,"running"); g.wait_for_timeout(200); assert button.get_attribute("aria-pressed")=="true"; print("choice is remembered; sound starts with the first tap")
    button.click(); state(g,"suspended"); g.reload(); g.wait_for_selector(".stage"); g.locator("h1").click(); g.wait_for_timeout(600); assert ears(g)["n"]==0 and button.get_attribute("aria-pressed")=="false"; print("switched off, and that is remembered too")
    button.click(); state(g,"running"); until(g,"ears.contexts[1]?.state==='running'"); tune=game if Path(__file__).parents[2].joinpath(f"web/tunes/{game}-day.mp3").exists() else "gate"; until(g,f"ears.tunes.includes('{tune}')"); button.click(); state(g,"suspended"); until(g,"ears.contexts[1].state==='suspended'"); print("the music goes with the same button, and plays the tune of the island, or that of the park where there is none")
    for w,h in ((1280,900),(390,844),(360,740)):
        m=opened(context(w,h,has_touch=w<900)); line=lambda q:(lambda r:r["y"]+r["height"]/2)(m.locator(q).first.bounding_box()); r=m.locator("button.sound").bounding_box(); wide=m.evaluate("document.documentElement.scrollWidth<=innerWidth"); assert r["height"]>=44 and r["y"]+r["height"]<=h and r["x"]>=0 and r["x"]+r["width"]<=w and wide,(w,r); m.screenshot(path=f"shots/sound-off-{eng}-{game}-{w}.png")
        (m.locator("button.sound").tap if w<900 else m.locator("button.sound").click)(); state(m,"running"); assert abs(line("button.sound")-line("header > a"))<12,(w,"the button does not fit"); m.screenshot(path=f"shots/sound-on-{eng}-{game}-{w}.png")
        m.evaluate("sessionStorage.clear()"); m.reload(); m.wait_for_selector(".stage"); m.screenshot(path=f"shots/sound-waiting-{eng}-{game}-{w}.png"); assert "點一下" in m.locator("button.sound").inner_text() and m.locator("button.sound").bounding_box()["height"]<50 and abs(line("button.sound")-line("header > a"))<12 and m.evaluate("document.documentElement.scrollWidth<=innerWidth"),(w,"the longer text does not fit"); m.close()
    print("button fits and works at 1280, 390 and 360 wide")
    m=opened(context(1280,900)); m.locator("button.sound").click(); state(m,"running"); m.goto(U+"?table=1&here"); m.wait_for_selector(".stage"); m.locator("h1").click(); m.wait_for_timeout(1500); assert ears(m)["n"]==0; m.close(); print("a match inside another page is silent")
    q=context(1280,900,reduced_motion="reduce"); m=opened(q); m.locator("button.sound").click(); state(m,"running"); go=m.get_by_role("button",name="跳到目前進度"); end=time.time()+45
    # Every new match begins paused for these viewers.
    while sum(s["sound"] not in LOOPS for s in ears(m)["starts"])<2:
        assert time.time()<end,"no sounds with reduced motion"
        if go.is_visible(): go.click()
        m.wait_for_timeout(200)
    assert all(s["ahead"]>=-0.02 for s in ears(m)["starts"]); print("reduced motion: sounds follow the still picture")
    print(eng,game,"errors",errors); assert not errors
