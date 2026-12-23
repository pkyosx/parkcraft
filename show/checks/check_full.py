"""A full park: what new and present viewers read, and when the page asks again. check_full.py ENGINE PORT FULL_FILE, served with FULL_FILE and RETRY=6"""
import sys,time
from pathlib import Path
from playwright.sync_api import sync_playwright
eng,port=sys.argv[1:3]; full=Path(sys.argv[3]); U=f"http://127.0.0.1:{port}"; TEXT="現在觀眾滿了，請過幾分鐘再來"; bad=[]
def ok(name,good,seen=""):
    print("ok  " if good else "FAIL",name,seen); good or bad.append(name)
def says(g): return g.locator(".message",has_text=TEXT)
with sync_playwright() as p:
    b=getattr(p,eng).launch()
    for path in ("/","/reversi"):
        for w,h in ((1280,800),(390,664)):
            name=f"{path} {w}"; full.unlink(missing_ok=True); full.touch(); asked=[]
            g=b.new_context(viewport={"width":w,"height":h}).new_page(); g.on("pageerror",lambda e:bad.append(str(e)))
            g.on("request",lambda r:"/api/live" in r.url and asked.append(time.time()))
            g.goto(U+path); says(g).wait_for(timeout=5000); ok(name+" says so to a newcomer",True)
            g.wait_for_timeout(4000); ok(name+" waits for Retry-After",len(asked)==1,len(asked))
            full.unlink(); says(g).wait_for(state="detached",timeout=9000); g.wait_for_selector(".lobby" if path=="/" else ".watch",timeout=5000); ok(name+" comes in by itself",True)
            full.touch(); lost=g.locator(".full",has_text=TEXT); lost.wait_for(timeout=9000); ok(name+" says so to a viewer who lost the place",g.locator(".lobby" if path=="/" else ".watch").count()==1)
            seen="()=>{const a=document.querySelector('.full').getBoundingClientRect(),b=document.querySelector('header a').getBoundingClientRect();return {top:a.top,bottom:a.bottom,left:a.left,right:a.right,logo:b.top}}"
            box=g.evaluate(seen); ok(name+" is at the top, above the logo",box["top"]==0 and box["left"]>=0 and box["right"]<=w and box["logo"]>=box["bottom"],box)
            g.mouse.move(w/2,h/2); g.evaluate("scrollTo(0,400)"); g.wait_for_timeout(200); box=g.evaluate(seen); ok(name+" stays in sight after scrolling",box["top"]==0,box); g.evaluate("scrollTo(0,0)"); g.wait_for_timeout(200)
            if path=="/": ok(name+" leaves the zoom buttons free",g.evaluate("()=>[...document.querySelectorAll('.pano-zoom button')].every(b=>{const r=b.getBoundingClientRect();return b.contains(document.elementFromPoint(r.left+r.width/2,r.top+r.height/2))})"))
            g.screenshot(path=f"shots/full-{path.strip('/') or 'home'}-{w}-{eng}.png"); g.context.close()
    b.close()
full.unlink(missing_ok=True); print("bad",bad); sys.exit(bool(bad))
