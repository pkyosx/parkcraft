"""One key moment on three pages at once: python checks/check_moment.py PATH STEP SECONDS NAME [webkit].
Records the desktop and phone pages and checks pace, caption, sync and still mode."""
import json,sys,time
from playwright.sync_api import sync_playwright
path,at,secs,name=sys.argv[1],int(sys.argv[2]),float(sys.argv[3]),sys.argv[4]; U="http://127.0.0.1:"+__import__("os").environ["PORT"]+"/"+path
eng=(sys.argv[5:] or ["chromium"])[0]
S="""()=>{const m=document.querySelector('.move'),c=document.querySelector('.camera'),b=document.querySelector('.small .board');return{step:+m.dataset.step,frame:+m.dataset.frame,line:document.querySelector('.bubble:not(.quiet)')?.textContent??'',zoom:c?new DOMMatrix(getComputedStyle(c).transform).a:(b.dataset.w??=b.viewBox.baseVal.width,b.dataset.w/b.viewBox.baseVal.width),over:document.documentElement.scrollWidth-innerWidth,look:[...document.querySelectorAll('.outlook')].map(e=>e.innerText.replace(/\\s+/g,' '))}}"""
with sync_playwright() as p:
    b=getattr(p,eng).launch(); pages={}
    for key,w,h,extra in(("desktop",1280,860,{}),("phone",390,844,{}),("calm",390,844,dict(reduced_motion="reduce"))):
        size=dict(width=w,height=h); c=b.new_context(viewport=size,**extra,**({} if key=="calm" else dict(record_video_dir="rec",record_video_size=size))); g=c.new_page()
        g.on("pageerror",lambda e:print("ERR",e)); g.on("request",lambda r:None if r.url.startswith(("http://127.0.0.1:"+__import__("os").environ["PORT"]+"","data:")) else print("OUTSIDE",r.url)); g.goto(U); g.wait_for_selector(".status"); pages[key]=g
    calm=pages["calm"]; calm.locator(".bar button:not([hidden], .hands)").click()
    t=time.time(); log={k:[] for k in pages}; shot=set()
    while time.time()-t<secs:
        for k,g in pages.items():
            s=g.evaluate(S); s["t"]=time.time()-t; log[k].append(s)
            if s["step"]==at and k not in shot and (k=="calm" or s["zoom"]>1.15) and s["line"] and s["t"]-next(x["t"] for x in log[k] if x["step"]==at)>(1.4 if "reversi" in path else 1.2): shot.add(k); g.screenshot(path=f"shots/{name}-{k}.png")
        pages["desktop"].wait_for_timeout(60)
    for k,rows in log.items():
        on=[r for r in rows if r["step"]==at]; other=[r for r in rows if r["step"]!=at]
        print(k,"moment lasts",round(on[-1]["t"]-on[0]["t"],1),"max zoom",round(max(r["zoom"] for r in on),2),"zoom elsewhere",round(max(r["zoom"] for r in other),2),"at its end",round(on[-1]["zoom"],2),"overflow",max(r["over"] for r in rows),"samples",len(rows)); seen=[]
        for r in rows:
            if r["line"] and r["line"] not in[x[1] for x in seen]: seen.append((r["step"],r["line"],r["look"]))
        for x in seen: print("  ",*x)
    print("shots",sorted(shot)); v={k:pages[k].video.path() for k in("desktop","phone")}; [g.context.close() for g in pages.values()]; json.dump({k:str(x) for k,x in v.items()},open(f"rec/{name}.json","w"))
