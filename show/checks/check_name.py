"""The window that asks for a name, against the real server with cheers, guesses and names open: python check_name.py ENGINE PORT
Every viewer is a browser context of its own. Screenshots go to shots/."""
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright
eng,port=sys.argv[1],sys.argv[2]; U=f"http://127.0.0.1:{port}"; step=lambda *a:print("ok",*a,flush=True); Path("shots").mkdir(exist_ok=True)
with sync_playwright() as p:
    b=getattr(p,eng).launch(); errors=[]; n=0
    def page(path,w=1280,h=900,**k):
        g=b.new_context(viewport={"width":w,"height":h},**k).new_page(); g.set_default_timeout(15000); g.on("pageerror",lambda e:errors.append(str(e))); g.goto(U+path); return g
    shot=lambda g,name:g.screenshot(path=f"shots/name-{name}-{eng}.png")
    card=lambda g:g.locator(".name-card"); field=lambda g:card(g).locator("input"); hello=lambda g,t:card(g).get_by_text(f"你好，{t}",exact=True).wait_for()
    def save(g,name): field(g).fill(name); g.get_by_role("button",name="就用這個名字").click()
    def act(g):
        """Cheers for real when a match is on, and otherwise guesses."""
        g.locator('.cheer button[aria-label^="送"]:enabled,.guess button[aria-pressed]').first.click(timeout=120000)
    def inside(g,*others):
        box=card(g).bounding_box(); size=g.viewport_size; assert box["x"]>=0 and box["y"]>=0 and box["x"]+box["width"]<=size["width"] and box["y"]+box["height"]<=size["height"]+1,box
        for other in others:
            o=g.locator(other).bounding_box(); assert box["x"]>=o["x"]+o["width"]-1 or o["x"]>=box["x"]+box["width"]-1 or box["y"]>=o["y"]+o["height"]-1 or o["y"]>=box["y"]+box["height"]-1,(other,box,o)
        assert g.evaluate("document.documentElement.scrollWidth<=innerWidth")
    def reachable(g):
        under=g.evaluate("""()=>[...document.querySelectorAll('.world button,.world a')].filter(b=>{const r=b.getBoundingClientRect(),x=r.x+r.width/2,y=r.y+r.height/2; return r.width&&getComputedStyle(b).pointerEvents!=="none"&&x>0&&y>0&&x<innerWidth&&y<innerHeight&&document.elementFromPoint(x,y)?.closest('.name-card')}).map(b=>b.textContent||b.ariaLabel)"""); assert not under,under
    for size,w,h in (("wide",1280,900),("phone",390,844)):
        k={"has_touch":size=="phone"}
        for path in ("/","/grid"):
            g=page(path,w,h,**k); g.wait_for_timeout(2500); assert card(g).count()==0; g.context.close()
        step(size,"the front page and the map do not ask")
        n+=1; g=page("/reversi",w,h,**k); g.locator(".bar").wait_for(); g.wait_for_timeout(1500); assert card(g).count()==0; act(g); field(g).wait_for(); inside(g); assert not g.evaluate("document.activeElement?.closest('.name-card')"); shot(g,f"match-{size}-ask")
        g.evaluate("scrollTo(0,document.documentElement.scrollHeight)"); g.wait_for_timeout(300); inside(g,"footer"); g.evaluate("scrollTo(0,0)")
        save(g,"管理員"); card(g).get_by_text("這個名字不能用").wait_for(); assert field(g).input_value()=="管理員"
        name=f"小魚 {n}"; save(g,name); card(g).wait_for(state="detached"); g.reload(); act(g); g.wait_for_timeout(2500); assert card(g).count()==0; step(size,"asked after the first cheer or guess, refused, named, and not asked again")
        g.goto(U+"/"); hello(g,name); g.wait_for_timeout(1500); inside(g,".world .zoom",".world .minimap"); reachable(g); shot(g,f"islands-{size}-hello")
        g.get_by_role("button",name="八爪樂園",exact=True).click(); g.locator(".world.park").wait_for(); g.wait_for_timeout(1500); inside(g,".world .zoom"); reachable(g); g.go_back(); g.locator(".world.island").wait_for(); g.wait_for_timeout(1500)
        g.get_by_role("button",name="改名").click(); inside(g); g.get_by_role("button",name="不改了").click(); hello(g,name)
        if size=="phone":
            g.set_viewport_size({"width":390,"height":664})
            for form in (False,True):
                if form: g.get_by_role("button",name="改名").click()
                for label in ("選單","島嶼") if form else ("選單","島嶼","找 AI"):
                    button=g.get_by_role("button",name=label,exact=True); button.click(); card(g).wait_for(state="hidden"); button.click(); card(g).wait_for()
            g.get_by_role("button",name="不改了").click(); g.set_viewport_size({"width":w,"height":h}); step("open lists have the room on a low phone")
        g.locator(".marks button[data-cell]").first.evaluate("b=>b.click()"); g.locator(".world.cell").wait_for(); assert not card(g).is_visible()
        g.goto(U+"/grid"); hello(g,name); g.wait_for_timeout(1500); inside(g,".mini",".zoom"); step(size,"greeted on the front page and on the map")
    long=page("/reversi",390,844); act(long); field(long).wait_for(); save(long,"很長的名字"*4); card(long).wait_for(state="detached"); long.goto(U+"/grid"); hello(long,"很長的名字"*4); inside(long,".mini",".zoom"); step("a long name fits between the buttons")
    long.goto(U+"/"); hello(long,"很長的名字"*4); long.get_by_role("button",name="改名").click(); assert long.evaluate("document.activeElement.tagName")=="INPUT"; save(long,"小魚 1"); card(long).get_by_text("這個名字不能用").wait_for(); save(long,"海星"); hello(long,"海星"); step("one name on both pages; a new one, but not somebody else's")
    x=page("/reversi"); act(x); field(x).wait_for(); x.get_by_role("button",name="先不取名").click(); card(x).wait_for(state="detached"); x.reload(); act(x); x.wait_for_timeout(2500); assert card(x).count()==0; x.goto(U+"/grid"); x.get_by_role("button",name="取個名字").click(); save(x,"<b>海葵</b>"); hello(x,"<b>海葵</b>"); step("without a name everything goes on, and it can still be given later")
    m=page("/",390,844); m.wait_for_timeout(1500); m.evaluate("()=>{const f=document.createElement('iframe'); f.src='/reversi?table=1&here'; f.style='position:fixed;inset:70px 0 0;width:100%;height:calc(100% - 70px);z-index:9;background:#1b1838'; f.id='seen'; document.body.append(f)}")
    f=m.frame_locator("#seen"); f.locator('.cheer button[aria-label^="送"]:enabled,.guess button[aria-pressed]').first.click(timeout=120000); f.locator(".name-card input").wait_for(); shot(m,"window-phone-ask"); f.locator(".name-card input").fill("寄居蟹"); f.get_by_role("button",name="就用這個名字").click(); hello(m,"寄居蟹"); step("a match in a window asks as well, and the page behind it greets")
    long.goto(U+"/privacy"); long.get_by_role("button",name="刪除這個瀏覽器的紀錄").click(); long.wait_for_function("document.getElementById('message').textContent.includes('你取的名字')"); long.goto(U+"/"); long.wait_for_timeout(1500); assert card(long).count()==0; o=page("/reversi"); act(o); field(o).wait_for(); save(o,"海星"); card(o).wait_for(state="detached"); step("deleting frees the name")
    assert not errors,errors; b.close()
print("PASS",eng)
