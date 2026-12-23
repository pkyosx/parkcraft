"""On the island no sign hides a name, every cell is named, and the small window never cuts a line in half on a phone."""
import sys,glob
from playwright.sync_api import sync_playwright
eng,port=sys.argv[1],sys.argv[2]
HIT="""()=>{const r=e=>e.getBoundingClientRect(),hit=(a,b)=>Math.max(0,Math.min(a.right,b.right)-Math.max(a.left,b.left))*Math.max(0,Math.min(a.bottom,b.bottom)-Math.max(a.top,b.top));const out=[];for(const s of document.querySelectorAll('.world .sign'))for(const n of document.querySelectorAll('.who-is:not(.walk) .tag b,.who-is:not(.walk) .tag small'))if(hit(r(s),r(n))>4)out.push(s.textContent+' over '+n.textContent);return out}"""
with sync_playwright() as p:
    b=getattr(p,eng).launch(); bad=[]; seen={}
    g=b.new_page(viewport={"width":1280,"height":1000}); m=b.new_context(viewport={"width":390,"height":844},has_touch=True).new_page()
    for x in (g,m): x.on("pageerror",lambda e:bad.append(str(e))); x.goto(f"http://127.0.0.1:{port}/island/reversi"); x.wait_for_selector(".who-is")
    for _ in range(100):
        for x in (g,m):
            for h in x.evaluate(HIT): seen[h]=seen.get(h,0)+1
        g.wait_for_timeout(120)
    print(eng,"signs over names of people standing still:",seen)
    print("cells:",[t for t in g.evaluate("[...document.querySelectorAll('.world svg text')].map(t=>t.textContent)") if t not in("Zz","報名")])
    models=set()
    for i in range(g.locator(".who-is").count()):
        w=g.locator(".who-is").nth(i); w.focus(); g.keyboard.press("Enter"); models.add(g.locator(".card p").first.inner_text().split(" · ")[1]); g.keyboard.press("Escape")
    print("models:",sorted(models)); g.screenshot(path=f"shots/labels-1280-{eng}.png")
    t=m.locator("button.table").first; t.focus(); m.keyboard.press("Enter"); m.wait_for_selector(".mini"); m.wait_for_timeout(600); m.screenshot(path=f"shots/labels-390-top-{eng}.png")
    m.evaluate("scrollTo(0,1e6)"); m.wait_for_timeout(500); m.screenshot(path=f"shots/labels-390-end-{eng}.png")
    print("phone: end of talk",m.evaluate("[Math.round(document.querySelector('.heard').getBoundingClientRect().bottom),Math.round(document.querySelector('.mini').getBoundingClientRect().top)]"),"overflow",m.evaluate("document.documentElement.scrollWidth-innerWidth"))
    m.locator(".mini-move").click(); print("moved to",m.locator(".mini").get_attribute("data-corner")); m.locator(".mini-move").click(); print("back to",m.locator(".mini").get_attribute("data-corner"))
    m.locator("header a").first.click(); m.goto(f"http://127.0.0.1:{port}/reversi"); m.wait_for_selector(".stage");
    m.evaluate("history.pushState(null,'','/hearts');dispatchEvent(new PopStateEvent('popstate'))"); m.wait_for_selector(".mini"); m.wait_for_timeout(700); m.screenshot(path=f"shots/labels-390-watch-{eng}.png")
    print("cheer buttons",m.evaluate("[...document.querySelectorAll('.cheer button')].map(b=>Math.round(b.getBoundingClientRect().bottom))"),"mini top",m.evaluate("Math.round(document.querySelector('.mini').getBoundingClientRect().top)")); print("problems",bad)
