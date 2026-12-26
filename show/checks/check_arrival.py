"""Coming in during a live match, then its end: python check_arrival.py PATH NAME ENGINE. Serve a match that is well under way.
The octopus first says where the match stands; after the result the next match is counted down; nothing moves with reduced motion."""
import os,re,sys,time
from playwright.sync_api import sync_playwright
path,name,eng=sys.argv[1:4]; bad=0
def want(ok,what):
    global bad; bad+=not ok; print("ok " if ok else "BAD",what)
S="()=>({line:document.querySelector('.bubble:not(.quiet)')?.textContent??'',status:document.querySelector('.stage .status')?.textContent??'',last:document.querySelector('.last')?.textContent??'',shout:!!document.querySelector('.shouted'),paper:!!document.querySelector('.paper'),places:!!document.querySelector('.places'),wide:document.documentElement.scrollWidth-innerWidth,intro:!!document.querySelector('.prologue'),high:document.querySelector('.stage')?.clientHeight??0})"
with sync_playwright() as p:
    b=getattr(p,eng).launch(); pages={}
    for k,o in dict(desktop=dict(viewport=dict(width=1280,height=860)),phone=dict(viewport=dict(width=390,height=844)),calm=dict(viewport=dict(width=390,height=844),reduced_motion="reduce")).items():
        g=b.new_context(**o).new_page(); g.on("pageerror",lambda e:want(False,str(e))); g.goto(f"http://127.0.0.1:{os.environ['PORT']}/{path}"); g.wait_for_selector(".bubble",timeout=15000); pages[k]=g
        if k=="calm": g.locator(".bar button:not([hidden], .hands)").click()  # it starts paused
    logs={k:[] for k in pages}; shot=set(); end=time.time()+75
    while time.time()<end and not all(any(r["intro"] for r in rows) for rows in logs.values()):
        for k,g in pages.items():
            r=g.evaluate(S); r["t"]=time.time(); logs[k].append(r); first=logs[k][0]["t"]
            for tag,when in(("arrive",r["t"]-first>.4),("last",bool(r["last"])),("shout",r["shout"]),("next",r["status"].startswith("下一場"))):
                if when and (k,tag) not in shot and not r["intro"]: shot.add((k,tag)); g.screenshot(path=f"shots/{name}-{k}-{tag}.png")
        pages["phone"].wait_for_timeout(80)
    for k,rows in logs.items():
        stage=[r for r in rows if not r["intro"]]; told=[r for r in stage if r["line"].startswith("現在是第")]
        print(k,"first:",stage[0]["line"],"| countdown:",next((r["status"] for r in stage if r["status"].startswith("下一場")),""))
        want(told and stage[0]["line"].startswith("現在是第"),f"{k}: says first where the match stands")
        if told: want(2.5<told[-1]["t"]-told[0]["t"]<5.5,f"{k}: for about four seconds ({told[-1]['t']-told[0]['t']:.1f})")
        want(any(re.match("下一場 ?\\d+ ?秒",r["status"]) for r in stage),f"{k}: counts down to the next match")
        want(any(r["shout"] for r in stage)==(k!="calm") and any(r["paper"] for r in stage)==(k!="calm"),f"{k}: big words and paper only with motion")
        if "hearts" in path: want(any(r["places"] for r in stage),f"{k}: the places are shown")
        else: want(any(r["last"] for r in stage),f"{k}: the last squares are counted")
        want(max(r["wide"] for r in rows)<=0,f"{k}: no sideways scrolling")
print("problems",bad); sys.exit(bad>0)
