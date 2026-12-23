"""On a phone with the address bar showing, the names, the scores and whose turn it is are above the board and inside the first screen."""
import sys
from playwright.sync_api import sync_playwright
eng,port=sys.argv[1],sys.argv[2]
J="""()=>{const b=s=>[...document.querySelectorAll(s)].map(e=>e.getBoundingClientRect()),P=b('.stage .plate'),S=b('.stage .status')[0],B=b('.stage .board')[0];return {plates:P.length,lowest:Math.round(Math.max(S.bottom,...P.map(p=>p.bottom))),board:Math.round(B.top),end:Math.round(B.bottom),over:document.documentElement.scrollWidth-innerWidth,cut:[...document.querySelectorAll('.stage .who strong')].filter(e=>e.scrollWidth>e.clientWidth+1).length}}"""
with sync_playwright() as p:
    b=getattr(p,eng).launch(); bad=[]
    for path,n in (("/reversi",2),("/hearts",4)):
        for w,h in ((390,664),(360,640)):
            g=b.new_context(viewport={"width":w,"height":h},device_scale_factor=2).new_page(); g.on("pageerror",lambda e:bad.append(str(e))); g.goto(f"http://127.0.0.1:{port}{path}"); g.wait_for_selector(".stage .status"); g.wait_for_timeout(9000); s=g.evaluate(J); print(eng,path,w,s); g.screenshot(path=f"shots/phone{path.replace('/','-')}-{w}-{eng}.png")
            if s["plates"]!=n or s["lowest"]>s["board"]+1 or s["lowest"]>h or s["over"] or s["cut"]: bad.append((path,w,s))
    print("problems",bad); assert not bad
