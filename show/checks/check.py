"""Every step on both layouts against the source match, plus sync, spoilers, pause and motion settings."""
import sys,glob,json,time,urllib.request as u
from playwright.sync_api import sync_playwright
eng,port,mid=sys.argv[1:4]; U=f"http://127.0.0.1:{port}/reversi"; G=json.load(open(f"games/{mid}.json"))["events"]
with sync_playwright() as p:
    b=getattr(p,eng).launch()
    def page(w,h,**k):
        g=b.new_context(viewport={"width":w,"height":h},**k).new_page(); g.on("pageerror",lambda e:print("ERR",e)); g.on("dialog",lambda d:print("DIALOG")); g.on("request",lambda r:None if r.url.startswith((U[:-7],"data:")) else print("OUTSIDE",r.url)); g.goto(U); g.wait_for_selector(".status"); return g
    S="()=>({step:+document.querySelector('.move').dataset.step,frame:+document.querySelector('.move').dataset.frame,line:(document.querySelector('.bubble:not(.quiet)')?.textContent??''),counts:[...document.querySelectorAll('.plate')].sort((a,b)=>a.className.localeCompare(b.className)).map(e=>+e.querySelector('b').textContent),status:document.querySelector('.status').textContent,ov:document.documentElement.scrollWidth-innerWidth,discs:document.querySelectorAll('.stage svg[role=img][aria-label=黑白棋棋盤] ellipse').length})"
    OVER=("獲勝","贏了","贏下","平手"); pages=[page(1280,860),page(390,844)]; late=None; seen={}; lines=[]; t=time.time(); drift=0; bad=0; calm=page(390,844,reduced_motion="reduce"); calm.wait_for_timeout(600); c1=calm.evaluate(S)
    while time.time()-t<75:
        a,c=(g.evaluate(S) for g in pages)
        if late is None and a["step"]>=20: late=page(700,900); late.wait_for_timeout(500); l=late.evaluate(S); a=pages[0].evaluate(S); print("joined late at",l["step"],"others at",a["step"]); bad+=abs(l["step"]-a["step"])>1; c=pages[1].evaluate(S)
        drift=max(drift,abs(a["step"]-c["step"]))
        for s in(a,c):
            assert s["ov"]==0
            if s["step"]>=1 and s["frame"]>=15 or (s["step"]>0 and not G[s["step"]]["move"].get("piece")):
                seen[s["step"]]=1; want=G[s["step"]]["position"]["scores"]
                if s["counts"]!=want: bad+=1; print("COUNT",s,want)
                if s["discs"]!=sum(want): bad+=1; print("DISCS",s["discs"],want)
            if s["step"]>0 and s["status"][:1]=="第":
                e=G[s["step"]]; m=e["move"]; tot=0
                if m.get("piece"): d=[max(abs(f["x"]-m["to"]["x"]),abs(f["y"]-m["to"]["y"])) for f in e.get("flipped") or []]; tot=9+max([7]+[12+3*x for x in d])
                if s["frame"]<tot-1 and "輪到" in s["status"] or m.get("piece") and s["frame"]>=tot and e["position"].get("seat") and "result" not in e["position"] and "輪到" not in s["status"] or not m.get("piece") and "停一手" not in s["status"]: bad+=1; print("TURN",s,tot)
            if s["line"] and (not lines or lines[-1][1]!=s["line"]): lines.append((s["step"],s["line"]))
            if s["step"]<len(G)-1 and any(x in s["line"] for x in OVER): bad+=1; print("SPOILER",s)
        if a["step"]==len(G)-1 and any(x in a["line"] for x in OVER): break
        pages[0].wait_for_timeout(45)
    pages[0].wait_for_timeout(300); bad+=pages[0].locator(".bar button:not([hidden], .hands)").count(); print("button shown at the end:",pages[0].locator(".bar button:not([hidden], .hands)").count())
    pages[0].screenshot(path=f"shots/end-{eng}-1280.png"); pages[1].screenshot(path=f"shots/end-{eng}-390.png")
    c2=calm.evaluate(S); calm.locator(".bar button:not([hidden], .hands)").click(); calm.wait_for_timeout(300); c3=calm.evaluate(S); print("reduced motion holds step",c1["step"],c2["step"],"then jumps to",c3["step"]); bad+=c1["step"]!=c2["step"]
    print(eng,mid,"steps checked",len(seen),"of",len(G)-1,"largest gap between viewers",drift,"problems",bad,"last",a["step"],a["counts"],a["status"]); print("\n".join(f"{n:3} {x}" for n,x in lines))
