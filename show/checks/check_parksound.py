"""The sounds of the islands on the island page and on the grid world: silent and not fetched until the first tap, remembered, silent when hidden, those of the place in the middle, and steps only while somebody walks.
check_parksound.py ENGINE PORT [folder for pictures], against a real server; the answers about the sky and the residents are replaced."""
import datetime,json,re,sys,time
from playwright.sync_api import sync_playwright
eng,port=sys.argv[1:3]; shots=sys.argv[3] if len(sys.argv)>3 else None; U=f"http://127.0.0.1:{port}"
EARS="""(()=>{window.ears={contexts:[],files:[],starts:[]};const A=window.AudioContext;window.AudioContext=class extends A{constructor(...a){super(...a);ears.contexts.push(this)}};
const f=window.fetch;window.fetch=async(...a)=>{const n=/sounds\\/(\\w+)\\.mp3/.exec(String(a[0]));if(n)ears.files.push(n[1]);const r=await f(...a);if(n){const b=r.arrayBuffer.bind(r);r.arrayBuffer=async()=>{const d=await b();d.sound=n[1];return d}}return r};
const d=BaseAudioContext.prototype.decodeAudioData;BaseAudioContext.prototype.decodeAudioData=async function(b,...a){const s=b.sound,r=await d.call(this,b,...a);r.sound=s;return r};
const walks=()=>window.park?park.drawn.spots.filter(s=>s.posture==='walk').map(s=>s.id):window.grid?grid.zones.flatMap(z=>z.people).filter(p=>p.walk).map(p=>p.id):[];
const s=AudioBufferSourceNode.prototype.start;AudioBufferSourceNode.prototype.start=function(...a){ears.starts.push({sound:this.buffer.sound,rate:this.playbackRate.value,walks:walks()});return s.call(this,...a)};
window.hide=on=>{Object.defineProperty(document,'hidden',{configurable:true,get:()=>on});document.dispatchEvent(new Event('visibilitychange'))}})()"""
PAGES={"island":"/?island=gate&cell=jail","grid":"/grid"}
MOVE={"island":"([cell])=>park.go({island:'gate',zone:1,cell})","grid":"([cell])=>{const p=grid.grid.islands.find(({id})=>id==='gate').places.find(({id})=>id==='gate/'+cell);grid.fly({x:p.at[0]+6,y:p.at[1]+6,k:48})}"}
STEPS=("step_wood","step_stone","step_grass","step_sand","step_rock","step_ice","snow_step")
walking={"on":False}
def people(now):
    """One who walks to and fro between the plaza and the arch while asked to, and one who stands on the pier."""
    at=lambda s:(now+datetime.timedelta(seconds=s)).isoformat().replace("+00:00","Z")
    turn=int(now.timestamp())//7; spot=lambda n:"plaza" if n%2 else "arch"
    track=[{"t":at((turn+n)*7-now.timestamp()),"cell":spot(turn+n),"at":[.5,.5],"do":"walk"} for n in range(-3,4)] if walking["on"] else [{"t":at(-60),"cell":"plaza","at":[.5,.5],"do":"stand"}]
    one=lambda i,track:{"id":i,"name":i,"kind":"ai","color":2,"asleep":False,"holding":[],"track":track}
    return [one("walker",track),one("stander",[{"t":at(-60),"cell":"pier","at":[.5,.5],"do":"stand"}])]
def answer(route):
    r=route.fetch(); d=r.json() if r.ok else {}; now=datetime.datetime.fromisoformat(d["now"].replace("Z","+00:00")) if "now" in d else None
    if "islands" in d: d.update(sky="day",christmas=False)
    elif now: d=dict(now=d["now"],full=True,speech=[],ground=[],residents=people(now) if route.request.url.split("?")[0].endswith("/gate/1") else [])
    route.fulfill(response=r,json=d)
with sync_playwright() as p:
    b=getattr(p,eng).launch(args=["--autoplay-policy=user-gesture-required"] if eng=="chromium" else []); errors=[]
    def fresh(w=1280,h=800,**k):
        c=b.new_context(viewport={"width":w,"height":h},has_touch=w<900,**k); c.add_init_script(EARS); c.route(re.compile(r"/api/islands(/\w+/\d+)?(\?.*)?$"),answer); g=c.new_page(); g.set_default_timeout(20000)
        g.on("pageerror",lambda e:"access control checks" in str(e) or errors.append(str(e))); return g
    state=lambda g:g.evaluate("ears.contexts[0]?.state")
    def until(g,what,seconds=20):
        end=time.time()+seconds
        while not g.evaluate(what): assert time.time()<end,("never came true",what,g.url,g.evaluate("[ears.files,ears.starts.slice(-9)]"),state(g)); g.wait_for_timeout(50)
    READY={"island":"window.park?.drawn.spots.length>0||window.park?.focus.cell==='jail'","grid":"!!window.grid?.camera&&grid.zones.length>0"}
    button="button.sound"; files=lambda g:set(g.evaluate("ears.files")); heard=lambda g:{s["sound"] for s in g.evaluate("ears.starts")}
    def go(g,name,path=None): g.goto(U+(path or PAGES[name])); g.wait_for_selector(button); until(g,READY[name]); g.wait_for_timeout(1200)
    for name in PAGES:
        walking["on"]=False; g=fresh(); go(g,name); speaker=g.locator(button)
        g.wait_for_timeout(600)
        assert speaker.get_attribute("aria-label")=="點一下放音樂" and speaker.get_attribute("aria-pressed")=="false" and not files(g) and not g.evaluate("ears.contexts.length"),(name,files(g)); print(name,"silent at first, nothing fetched")
        g.evaluate(MOVE[name],["jail"]); g.wait_for_timeout(1500); speaker.click(); until(g,"ears.contexts[0]?.state==='running'"); until(g,"['waves','birds','jail'].every(n=>ears.starts.some(s=>s.sound===n))")
        assert speaker.get_attribute("aria-label")=="聲音開著" and speaker.get_attribute("aria-pressed")=="true" and not files(g)&{"pier","plaza","chimes"},(name,files(g)); print(name,"on: sea, sky and the place in the middle only",sorted(files(g)))
        g.evaluate(MOVE[name],["pier"]); until(g,"ears.starts.some(s=>s.sound==='pier')"); assert "chimes" not in files(g); print(name,"at the pier its sound begins")
        for cell,loop in (("breeze","promenade"),("arch","arch"),("belltower","belltower"),("wall","notes"),("plaza","plaza"),("juice","juicebar"),("luggage","beach"),("cliff","cliff")): g.evaluate(MOVE[name],[cell]); until(g,f"ears.starts.some(s=>s.sound==='{loop}')")
        print(name,"each of the ten places of the first island has its own sound"); g.wait_for_timeout(1500); assert not heard(g)&set(STEPS),(name,heard(g))
        g.evaluate(MOVE[name],["plaza"]); walking["on"]=True; until(g,"ears.starts.some(s=>/step/.test(s.sound))",40); g.wait_for_timeout(5000); steps=[s for s in g.evaluate("ears.starts") if s["sound"] in STEPS]
        assert {s["sound"] for s in steps}=={"step_stone"} and all("walker" in s["walks"] for s in steps),(name,steps); print(name,len(steps),"steps, on stone, all while somebody is drawn walking")
        g.evaluate("hide(true)"); until(g,"ears.contexts[0].state==='suspended'"); n=len(g.evaluate("ears.starts")); g.wait_for_timeout(2500); assert len(g.evaluate("ears.starts"))==n,name; g.evaluate("hide(false)"); until(g,"ears.contexts[0].state==='running'"); print(name,"silent while hidden, and goes on after")
        # Without this a browser that allows it goes on with the tune before a tap.
        g.evaluate("sessionStorage.clear()"); g.reload(); g.wait_for_selector(button); until(g,READY[name]); g.wait_for_timeout(500); assert speaker.get_attribute("aria-label")=="點一下放音樂" and not files(g),(name,files(g)); g.mouse.click(640,300); until(g,"ears.contexts[0]?.state==='running'"); assert speaker.get_attribute("aria-pressed")=="true"; print(name,"remembered, and starts with the first tap")
        speaker.click(); until(g,"ears.contexts.length===2&&ears.contexts.every(c=>c.state==='suspended')"); g.reload(); g.wait_for_selector(button); g.wait_for_timeout(500); g.mouse.click(640,300); g.wait_for_timeout(500); assert speaker.get_attribute("aria-label")=="放音樂" and not files(g); print(name,"off is remembered too, and the music stops with it"); g.context.close()
    walking["on"]=True
    for w,h in ((1280,800),(390,844),(360,740)):
        for name,path in {"park":"/?island=all","island":"/?island=gate","cell":"/?island=gate&cell=plaza","grid":"/grid"}.items():
            g=fresh(w,h); g.goto(U+path); g.wait_for_selector(button); g.wait_for_timeout(2500); speaker=g.locator(button); boxes=[x.bounding_box() for x in g.locator(".zoom button").all()]
            assert len(boxes)>=3 and all(r["height"]>=44 and r["width"]>=44 and r["x"]>=0 and r["x"]+r["width"]<=w and r["y"]>=0 and r["y"]+r["height"]<=h for r in boxes),(name,w,boxes)
            assert all(a["y"]+a["height"]<=c["y"] or c["y"]+c["height"]<=a["y"] or a["x"]+a["width"]<=c["x"] or c["x"]+c["width"]<=a["x"] for n,a in enumerate(boxes) for c in boxes[n+1:]) and g.evaluate("document.documentElement.scrollWidth<=innerWidth"),(name,w,boxes)
            covered=[g.evaluate("([x,y])=>!document.elementFromPoint(x,y).closest('.zoom button')",[r["x"]+r["width"]/2,r["y"]+r["height"]/2]) for r in boxes]; assert not any(covered),(name,w,covered)
            (speaker.tap if w<900 else speaker.click)(); until(g,"ears.contexts[0]?.state==='running'"); g.wait_for_timeout(300)
            if shots: g.screenshot(path=f"{shots}/parksound-{eng}-{name}-{w}.png")
            g.context.close()
    print("the button fits, is on top and works at 1280, 390 and 360 wide"); print(eng,"errors",errors); assert not errors
