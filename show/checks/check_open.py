"""Opening the page of a game while a match is on never shows the introduction of the next one first: PORT=.. python checks/check_open.py PATH [chromium|webkit]"""
import os,re,sys
from playwright.sync_api import sync_playwright
path=sys.argv[1]; engine=(sys.argv[2:] or ["chromium"])[0]; U=f"http://127.0.0.1:{os.environ['PORT']}/{path}"; bad=0
def want(ok,what):
    global bad; bad+=not ok; print("ok " if ok else "BAD",what,flush=True)
with sync_playwright() as p:
    b=getattr(p,engine).launch()
    for k,o in dict(wide={},phone=dict(viewport=dict(width=390,height=844)),calm=dict(reduced_motion="reduce")).items():
        g=b.new_context(**o).new_page(); asked=[]; g.on("request",lambda r:asked.append(r.url)); g.on("pageerror",lambda e:want(False,str(e)))
        g.add_init_script("window.told=0;new MutationObserver(()=>{if(document.querySelector('.prologue'))told++}).observe(document,{childList:true,subtree:true})")
        g.goto(U); g.wait_for_selector(".watch .stage",timeout=15000); g.wait_for_timeout(500)
        shown=g.locator(".watch[data-show]").get_attribute("data-show"); others={x for x in asked if "/api/story/" in x and not x.endswith("/"+shown)}
        want(g.evaluate("told")==0 and not others,f"{k}: goes straight to the match ({g.evaluate('told')} times the introduction, stories of other matches {len(others)})")
    b.close()
print("problems",bad); sys.exit(bool(bad))
