"""The music of the park on its three pages: silent and not fetched until the first tap, switched off together with the sounds, remembered, changed by the time of day, and that of the island when the decorations are gone.
check_tunes.py ENGINE PORT [folder for pictures], against a real server; the answers about the season and the sky are replaced."""
import re,sys,time
from playwright.sync_api import sync_playwright
eng,port=sys.argv[1:3]; shots=sys.argv[3] if len(sys.argv)>3 else None; U=f"http://127.0.0.1:{port}"
EARS="""(()=>{window.ears={contexts:[],files:[],starts:[]};const A=window.AudioContext;window.AudioContext=class extends A{constructor(...a){super(...a);ears.contexts.push(this)}};
const f=window.fetch;window.fetch=(...a)=>{const n=/tunes\\/(.+)\\.mp3/.exec(String(a[0]));if(n)ears.files.push(n[1]);return f(...a)};
const s=AudioBufferSourceNode.prototype.start;AudioBufferSourceNode.prototype.start=function(at,offset){if(!this.loop)return s.call(this,...arguments);ears.tune=this.context;ears.starts.push({offset,from:this.loopStart,to:this.loopEnd,long:this.buffer.duration});return s.call(this,at,offset)};
window.all=state=>ears.contexts.length>0&&ears.contexts.every(c=>c.state===state);window.hide=on=>{Object.defineProperty(document,'hidden',{configurable:true,get:()=>on});document.dispatchEvent(new Event('visibilitychange'))}})()"""
PAGES={"home":"/","island":"/island/","grid":"/grid"}
with sync_playwright() as p:
    b=getattr(p,eng).launch(args=["--autoplay-policy=user-gesture-required"] if eng=="chromium" else []); errors=[]
    park={"christmas":True,"sky":"day"}
    def answer(route):
        r=route.fetch(); d=r.json() if r.ok else {}
        if "now" in d: d.update(park); d["now"]=d["now"][:11]+("04" if park["sky"]=="day" else "14")+d["now"][13:]
        route.fulfill(response=r,json=d)
    def fresh(w=1280,h=800):
        c=b.new_context(viewport={"width":w,"height":h},has_touch=w<900); c.add_init_script(EARS); c.route(re.compile(r"/api/(live|islands)$"),answer); g=c.new_page(); g.set_default_timeout(20000)
        g.on("pageerror",lambda e:"access control checks" in str(e) or errors.append(str(e))); return g
    state=lambda g:g.evaluate("ears.contexts.map(c=>c.state)")
    def until(g,what):
        end=time.time()+15
        while not g.evaluate(what): assert time.time()<end,("never came true",what,g.url,g.evaluate("ears.starts"),state(g)); g.wait_for_timeout(50)
    button="button.sound"
    def drag(g): g.mouse.move(640,500); g.mouse.down(); g.mouse.move(600,480,steps=4); g.mouse.up()
    for name,path in PAGES.items():
        g=fresh(); g.goto(U+path); g.wait_for_selector(button); g.wait_for_timeout(600)
        assert g.locator(button).get_attribute("aria-pressed")=="false" and not g.evaluate("ears.files.length") and not g.evaluate("ears.contexts.length"),name
        drag(g); until(g,"ears.starts.length===1&&ears.contexts.length===2&&all('running')"); s=g.evaluate("ears.starts[0]"); assert s["to"]+.4<=s["long"] and s["offset"]<1,s
        assert g.locator(button).get_attribute("aria-pressed")=="true" and g.evaluate("navigator.audioSession?.type??'ambient'")=="ambient"
        g.evaluate("hide(true)"); until(g,"all('suspended')"); g.evaluate("hide(false)"); until(g,"all('running')"); assert g.evaluate("ears.starts.length")==1
        g.locator(button).click(); until(g,"all('suspended')"); g.reload(); g.wait_for_selector(button); drag(g); g.wait_for_timeout(400); assert not g.evaluate("ears.files.length+ears.contexts.length") and g.locator(button).get_attribute("aria-pressed")=="false",("switched off is remembered",name)
        g.locator(button).click(); until(g,"ears.starts.length===1&&all('running')"); assert g.evaluate("navigator.audioSession?.type??'playback'")=="playback"; g.evaluate("localStorage.setItem('octopark-music','off')"); g.evaluate("sessionStorage.clear()"); g.reload(); g.wait_for_selector(button); drag(g); until(g,"all('running')"); g.wait_for_timeout(400); assert not g.evaluate("ears.files.length") and g.evaluate("ears.contexts.length")==1,("music that was switched off by its old button stays off",name)
        g.context.close()
    print("three pages: silent and nothing fetched at first, begins when the map is dragged, one button for all, silent when hidden, off is remembered")
    g=fresh(); g.goto(U+"/"); g.locator(button).click(); until(g,"ears.starts.length===1"); g.wait_for_timeout(2500)
    for path in ("/grid","/island/"):
        g.goto(U+path); g.wait_for_selector(button); g.wait_for_timeout(300)
        if g.locator(button).get_attribute("aria-pressed")=="false": assert not g.evaluate("ears.starts.length"); g.mouse.click(640,300)
        until(g,"ears.starts.length===1&&ears.tune.state==='running'"); assert g.evaluate("ears.starts[0].offset")>2,g.evaluate("ears.starts[0]")
    print("the choice goes along to the next page, and the tune goes on where it was"); g.context.close()
    for name,path in PAGES.items():
        park.update(christmas=True,sky="day"); g=fresh(); g.goto(U+path); g.wait_for_selector(button); g.locator(button).click(); until(g,"ears.starts.length===1")
        park["sky"]="night"; until(g,"ears.starts.length===2"); assert g.evaluate("ears.files.join()")=="christmas-day,christmas-night"
        park["christmas"]=False; until(g,"ears.starts.length===3"); assert g.evaluate("ears.files.at(-1)")=="gate-night"
        park["sky"]="day"; until(g,"ears.starts.length===4"); assert g.evaluate("ears.files.at(-1)")=="gate-day"
        # The sky changes in the middle of the tune: as far into it as the night was, give or take the moment it began.
        assert g.evaluate("ears.starts[3].offset")>1,g.evaluate("ears.starts"); g.context.close()
    # From one island to another on the same page, and on to the page of a match.
    g=fresh(); g.goto(U+"/island/hearts"); g.wait_for_selector(button); g.wait_for_timeout(600); g.locator(button).click(); until(g,"ears.starts.length===1"); assert g.evaluate("ears.files.join()")=="hearts-day",g.evaluate("ears.files")
    g.wait_for_timeout(2500); g.evaluate("history.pushState(null,'','/island/reversi');dispatchEvent(new PopStateEvent('popstate'))"); until(g,"ears.starts.length===2")
    assert g.evaluate("ears.files.join()")=="hearts-day,reversi-day" and g.evaluate("ears.starts[1].offset")>3,g.evaluate("ears.starts")
    park["sky"]="dusk"; until(g,"ears.starts.length===3"); assert g.evaluate("ears.files.at(-1)")=="reversi-dusk"
    g.goto(U+"/hearts"); g.wait_for_selector(button); g.mouse.click(640,700); until(g,"ears.starts.length===1&&ears.tune.state==='running'"); s=g.evaluate("ears.starts[0]"); f=g.evaluate("ears.files[0]"); assert f.startswith("hearts-") and s["offset"]>4,(f,s); g.context.close()
    print("each island has its own tune, and the next one goes on where the last one was, also on the page of a match")
    park.update(christmas=True,sky="day"); print("night brings the other tune; with the decorations away the island plays, and goes on in the middle when the sky changes")
    for w,h in ((1280,800),(390,844),(360,740)):
        for name,path in PAGES.items():
            g=fresh(w,h); g.goto(U+path); g.wait_for_selector(button); g.wait_for_timeout(1200); r=g.locator(button).bounding_box()
            assert r["height"]>=44 and r["width"]>=44 and r["x"]>=0 and r["x"]+r["width"]<=w and r["y"]+r["height"]<=h and g.evaluate("document.documentElement.scrollWidth<=innerWidth"),(name,w,r)
            assert g.evaluate("([x,y])=>!!document.elementFromPoint(x,y).closest('button.sound')",[r["x"]+r["width"]/2,r["y"]+r["height"]/2]),(name,w,"covered")
            g.locator(button).tap() if w<900 else g.locator(button).click()
            until(g,"ears.starts.length===1")
            if shots: g.screenshot(path=f"{shots}/tunes-{eng}-{name}-{w}.png")
            g.context.close()
    print("the button fits, is on top and works at 1280, 390 and 360 wide"); print(eng,"errors",errors); assert not errors
