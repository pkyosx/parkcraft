"""Front page: each card shows the same step as the page that plays the match, keeps updating after a visit, and nothing overflows."""
import sys,glob,json,time,urllib.request as u
from playwright.sync_api import sync_playwright
eng=sys.argv[1]; U="http://127.0.0.1:18761"
CARD="""()=>[...document.querySelectorAll('.lobby .peek')].map(a=>({kind:a.getAttribute('href').split('?')[0].slice(1),scores:[...a.querySelectorAll('li b')].map(b=>+b.textContent),names:[...a.querySelectorAll('li span')].map(b=>b.textContent),pieces:a.querySelectorAll('svg *').length,top:a.querySelector('svg').getBoundingClientRect().top,bottom:a.querySelector('svg').getBoundingClientRect().bottom,text:a.innerText.replace(/\\n/g,' | ')}))"""
with sync_playwright() as p:
    b=getattr(p,eng).launch(); bad=[]
    def page(path,w,h,**k):
        g=b.new_context(viewport={"width":w,"height":h},**k).new_page(); g.on("pageerror",lambda e:bad.append(str(e))); g.on("dialog",lambda d:bad.append("dialog")); g.goto(U+path); return g
    wide=page("/",1280,900); phone=page("/",390,844); tiny=page("/",360,740); calm=page("/",1280,900,reduced_motion="reduce")
    wide.wait_for_selector(".peek li b"); wide.wait_for_timeout(9000)
    for n,g in (("1280",wide),("390",phone),("360",tiny),("calm",calm)):
        print(n,"overflow",g.evaluate("document.documentElement.scrollWidth-innerWidth"),[(c["kind"],round(c["top"]),round(c["bottom"])) for c in g.evaluate(CARD)]); g.screenshot(path=f"shots3/home-{n}-{eng}.png",full_page=n!="390"); 
    phone.screenshot(path=f"shots3/home-390-full-{eng}.png",full_page=True)
    print(wide.evaluate(CARD)[0]["text"])
    kind=wide.evaluate(CARD)[0]["kind"]; play=page("/"+kind,1280,900); play.wait_for_selector(".move[data-step]",state="attached"); play.wait_for_timeout(2500); same=diff=0; seen=set()
    sel={"reversi":['.plate.seat-1 b','.plate.seat-2 b'],"hearts":['.plate.bottom b','.plate.left b','.plate.top b','.plate.right b']}[kind]
    end=time.time()+float(sys.argv[2])
    while time.time()<end:
        q=lambda:play.evaluate("s=>s.map(x=>+document.querySelector(x)?.textContent)",sel)
        before=q(); card=[c for c in wide.evaluate(CARD) if c["kind"]==kind]; after=q()
        if card and before==after: ok=card[0]["scores"]==before; same+=ok; diff+=not ok; seen.add(tuple(before))
        wide.wait_for_timeout(300)
    print(kind,"card equals player",same,"differs",diff,"distinct scores",len(seen))
    wide.locator(".peek").first.click(); wide.wait_for_selector(".move[data-step]",state="attached"); one=wide.locator(".move").get_attribute("data-step"); wide.wait_for_timeout(12000); two=wide.locator(".move").get_attribute("data-step"); print("opened from card, still moving",one,"->",two)
    wide.locator("header a").first.click(); wide.wait_for_selector(".peek"); x=wide.evaluate(CARD)[0]["scores"]; mini=wide.locator(".mini").count(); wide.screenshot(path=f"shots3/home-mini-{eng}.png"); wide.wait_for_timeout(12000); print("back home, small window",mini,x,"->",wide.evaluate(CARD)[0]["scores"],"small window step",wide.locator(".mini").get_attribute("data-step") if mini else None)
    print("problems",sorted(set(bad)))
