"""Cheers between two viewers and a phone."""
import sys,glob,json,time,urllib.request as u
from playwright.sync_api import sync_playwright
eng,port,game=sys.argv[1:4]; U=f"http://127.0.0.1:{port}"
HIDE="""()=>{const r=e=>e.getBoundingClientRect(),bad=[];for(const i of document.querySelectorAll('.rising')){const a=r(i);for(const s of ['.stage .who strong','.stage .count','.stage .status','[data-card]','.stage .bubble:not(.quiet)'])for(const e of document.querySelectorAll(s)){const b=r(e),w=Math.min(a.right,b.right)-Math.max(a.left,b.left),h=Math.min(a.bottom,b.bottom)-Math.max(a.top,b.top);if(w>3&&h>3)bad.push(s)}}return [document.querySelectorAll('.rising').length,bad]}"""
with sync_playwright() as p:
    b=getattr(p,eng).launch(); errors=[]
    def page(who,w=1280,h=900,**k):
        c=b.new_context(viewport={"width":w,"height":h},extra_http_headers={"X-Test-Viewer":who},**k); g=c.new_page(); g.set_default_timeout(6000); g.on("pageerror",lambda e:errors.append(str(e))); g.on("dialog",lambda d:errors.append("dialog")); g.goto(f"{U}/{game}"); g.wait_for_selector(".cheer"); return g
    a,o,m=page("a"),page("b"),page("c",390,844,has_touch=True)
    totals=lambda g:[int(x.split()[-1]) for x in g.locator(".cheer em").all_inner_texts()]; n=len(totals(a))
    # one viewer cheers for every avatar in turn, the other must see all of it exactly once
    want=[0]*n; flew={"a":0,"o":0,"m":0}; bad=[]
    def watch(ms):
        t=time.time()
        while time.time()-t<ms/1000:
            for k,g in (("a",a),("o",o),("m",m)): c,h=g.evaluate(HIDE); flew[k]=max(flew[k],c); bad.extend((k,x) for x in h)
            a.wait_for_timeout(60)
    for seat in range(n):
        a.locator(".cheer label").nth(seat).click()
        for k in range(3):
            for _ in range(2+seat+k*2): a.locator(".cheer button").nth(k).click(); want[seat]+=1
        assert totals(a)[seat]==want[seat],(totals(a),want); watch(1500)
    watch(3500); print("cheers",want,"sender",totals(a),"others",totals(o),totals(m),"flying at once",flew,"hides",sorted(set(bad))); assert totals(a)==totals(o)==totals(m)==want and flew["o"] and flew["m"]
    a.wait_for_timeout(2600); assert a.locator(".rising").count()==0,"own cheers rose twice"
    o.locator(".others a").first.click(); o.wait_for_selector(".mini"); o.wait_for_timeout(700); assert o.locator(".mini .cheer").count()==0; hit=o.evaluate("()=>{const a=document.querySelector('.mini').getBoundingClientRect();return ['.cheer','.stage'].filter(s=>{const b=document.querySelector(s)?.getBoundingClientRect();return b&&a.left<b.right-1&&a.right>b.left+1&&a.top<b.bottom-1&&a.bottom>b.top+1})}"); print("small window covers",hit); o.screenshot(path=f"shots/room-mini-{eng}-{game}.png"); assert not hit
    r=page("d",reduced_motion="reduce"); r.locator(".cheer button").first.click(); q=[]; 
    for _ in range(4): r.wait_for_timeout(250); q.append(r.evaluate("document.querySelector('.rising')?.getAttribute('transform')"))
    print("reduced motion: picture stays put",len(set(x for x in q if x))==1); print(eng,game,"errors",errors); assert not errors and not bad
