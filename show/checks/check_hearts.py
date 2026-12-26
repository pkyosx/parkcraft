"""Every step of a hearts hand on both layouts against the source record."""
import sys,glob,json,time
from playwright.sync_api import sync_playwright
eng,port,mid=sys.argv[1:4]; U=f"http://127.0.0.1:{port}/hearts"; M=json.load(open(f"games/{mid}.json")); G=M["events"]
OVER=("獲勝","贏了","並列第一","自己變成 0 分","一張都沒漏","牠 0 分")
J="""()=>{const m=document.querySelector('.move'),o=['bottom','left','top','right'],b=document.querySelector('.stage svg[role=img][aria-label=傷心小棧牌桌]');return {step:+m.dataset.step,frame:+m.dataset.frame,line:(document.querySelector('.bubble:not(.quiet)')?.textContent??''),status:document.querySelector('.status').textContent,points:o.map(p=>+document.querySelector('.plate.'+p+' b').textContent),hands:[1,2,3,4].map(s=>b.querySelectorAll(`[data-hand="${s}"] > g > g`).length),cards:[...b.querySelectorAll('[data-card]')].map(e=>[+e.dataset.seat,e.dataset.card,e.querySelector('text')?.textContent??'']),ov:document.documentElement.scrollWidth-innerWidth}}"""
with sync_playwright() as p:
    b=getattr(p,eng).launch()
    def page(w,h,**k):
        g=b.new_context(viewport={"width":w,"height":h},**k).new_page(); g.on("pageerror",lambda e:print("ERR",e)); g.on("request",lambda r:None if r.url.startswith((U[:-6],"data:")) else print("OUTSIDE",r.url)); g.goto(U); g.wait_for_selector(".status"); return g
    P=[page(1280,860),page(390,844)]; calm=page(390,844,reduced_motion="reduce"); calm.wait_for_timeout(500); c1=calm.evaluate(J)["step"]
    bad=0; seen=set(); full=set(); lines=[]; t=time.time(); drift=0
    while time.time()-t<78:
        S=[g.evaluate(J) for g in P]; drift=max(drift,abs(S[0]["step"]-S[1]["step"]))
        for s in S:
            k=s["step"]
            if k<1: continue
            e=G[k]; q=e["position"]; err=[]
            if s["ov"]: err.append("overflow")
            if e["action"]=="play" and s["frame"]>=11:
                win=q["trick"].get("winner"); shown=[(a,c) for a,c,_ in s["cards"]]; want=[(x["seat"],x["card"]) for x in q["trick"]["plays"]]
                if s["frame"]<36 and shown!=want or win and s["frame"]>=49 and shown: err.append(("cards",shown,want))
                if s["frame"]<36 and any(r!=c[:-1] for _,c,r in s["cards"]): err.append(("rank",s["cards"]))
                if s["frame"]<36: full.add(k)
                if s["hands"]!=q["card_counts"]: err.append(("hands",s["hands"],q["card_counts"]))
                over=any(x in s["line"] for x in OVER)
                want=q["scores"] if over else q["points_taken"] if not win or s["frame"]>=45 else G[k-1]["position"]["points_taken"]
                if (not win or s["frame"]>=45 or s["frame"]<43) and s["points"]!=want and not(k==56 and s["points"]==q["scores"]): err.append(("points",s["points"],want))
                seen.add(k)
            if e["action"]=="pass" and k<4 and s["frame"]>=19:
                want=[10 if x else 13 for x in q["passed"]]; seen.add(k)
                if s["hands"]!=want: err.append(("pass",s["hands"],want))
            if k<56 and any(x in s["line"] for x in OVER): err.append("spoiler")
            if err: bad+=1; print(k,s["frame"],err) if bad<8 else None
            if s["line"] and (not lines or lines[-1][1]!=s["line"]): lines.append((k,s["line"]))
        if S[0]["step"]==56 and S[1]["step"]==56 and "共" in S[0]["status"] and "共" in S[1]["status"]: break
        P[0].wait_for_timeout(40)
    P[0].wait_for_timeout(300); P[0].screenshot(path=f"shots/{mid}-end-{eng}-1280.png"); P[1].screenshot(path=f"shots/{mid}-end-{eng}-390.png")
    same=calm.evaluate(J)["step"]==c1; f=S[0]; print("final",f["points"],G[56]["position"]["scores"],f["status"]); bad+=f["points"]!=G[56]["position"]["scores"]
    print(eng,mid,"steps checked",len(seen),"problems",bad,"largest gap",drift,"reduced motion holds",same); print("\n".join(f"{n:3} {x}" for n,x in lines))
