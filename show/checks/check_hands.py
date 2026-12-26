"""Everybody's cards on the live and the whole-match page: PORT=.. python check_hands.py MATCH ENGINE. They start open, the choice is kept, and every page follows it."""
import os,sys
from playwright.sync_api import sync_playwright
mid,eng=sys.argv[1:3]; U="http://127.0.0.1:"+os.environ["PORT"]; bad=0
def want(ok,what):
    global bad; bad+=not ok; print("ok " if ok else "BAD",what)
OPEN=".stage [data-open]"; BACKS=".stage [data-hand]:not([data-open])"
with sync_playwright() as p:
    b=getattr(p,eng).launch()
    for k,o in dict(desktop=dict(viewport=dict(width=1280,height=860)),phone=dict(viewport=dict(width=390,height=844)),calm=dict(viewport=dict(width=390,height=844),reduced_motion="reduce")).items():
        c=b.new_context(**o); g=c.new_page(); g.on("pageerror",lambda e:want(False,str(e)))
        for path,tag in(("/replay?match="+mid,"replay"),("/hearts","live")):
            g.goto(U+path); g.wait_for_selector(".bar .hands",timeout=15000)
            if tag=="replay": g.locator(".track input").fill("20")
            g.wait_for_selector(OPEN); name=f"{k} {tag}"
            want(g.locator(OPEN).count()==4 and g.locator(".bar .hands").inner_text()=="蓋牌",name+": four open hands at first")
            want(g.evaluate("document.documentElement.scrollWidth<=innerWidth"),name+": no sideways scrolling")
            r=g.evaluate("[...document.querySelectorAll('.bar > :not([hidden])')].map(e=>e.getBoundingClientRect()).map(r=>[r.left,r.right])"); want(all(x[1]<=y[0]+1 for x,y in zip(r,r[1:])),name+": nothing overlaps beside the title")
            g.screenshot(path=f"shots/hands-{eng}-{tag}-{k}.png")
            g.locator(".bar .hands").click(); g.wait_for_selector(BACKS); want(g.locator(OPEN).count()==0,name+": all closed at once")
            g.reload(); g.wait_for_selector(".bar .hands"); want(g.locator(".bar .hands").inner_text()=="亮牌" and g.locator(OPEN).count()==0,name+": still closed after coming back")
            if tag=="live": g.screenshot(path=f"shots/hands-{eng}-closed-{k}.png")
            g.locator(".bar .hands").click(); g.wait_for_selector(OPEN)
        c.close()
print("problems",bad); sys.exit(bad>0)
