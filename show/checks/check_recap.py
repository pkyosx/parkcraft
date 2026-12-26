"""The recap from a shared link: python checks/check_recap.py MATCH NAME [webkit]. Plays it on two layouts, then tries stills, scenes and an unfinished match."""
import json,sys,time
from playwright.sync_api import sync_playwright
mid,name=sys.argv[1:3]; U="http://127.0.0.1:"+__import__("os").environ["PORT"]+"/recap?match="; eng=(sys.argv[3:] or ["chromium"])[0]
S="()=>{const r=document.querySelector('.recap');return{t:+r.dataset.time,total:+r.dataset.total,step:+r.dataset.step,scene:document.querySelector('[aria-current]').textContent,line:document.querySelector('.bubble:not(.quiet)')?.textContent??'',over:document.documentElement.scrollWidth-innerWidth}}"
bad=0
def want(ok,what):
    global bad; bad+=not ok; print("ok " if ok else "BAD",what)
with sync_playwright() as p:
    b=getattr(p,eng).launch(); pages={}
    for k,w,h,extra in(("desktop",1280,900,{}),("phone",390,844,{}),("calm",390,844,dict(reduced_motion="reduce"))):
        size=dict(width=w,height=h); c=b.new_context(viewport=size,**extra,**({} if k=="calm" else dict(record_video_dir="rec",record_video_size=size))); g=c.new_page(); g.on("pageerror",lambda e:want(False,str(e))); g.goto(U+mid); g.wait_for_selector(".recap"); pages[k]=g
    want(all(g.evaluate("document.querySelector('header').getBoundingClientRect().bottom<=document.querySelector('.bar').getBoundingClientRect().top+1") for g in pages.values()),"the header leaves the title alone")
    t=time.time(); lines=[]; shot=set(); rows={k:g.evaluate(S) for k,g in pages.items()}; calm0=rows["calm"]
    while time.time()-t<rows["desktop"]["total"]/1000+2 or time.time()-t<70 and any(rows[k]["t"]<rows[k]["total"] for k in("desktop","phone")):
        for k in("desktop","phone"):
            r=rows[k]=pages[k].evaluate(S); bad+=r["over"]!=0
            if k=="desktop" and r["line"] and (not lines or lines[-1][1:]!=(r["scene"],r["line"])): lines.append((round(r["t"]/1000,1),r["scene"],r["line"]))
            if r["scene"]=="結果" and k not in shot and r["line"]: pages[k].wait_for_timeout(500); shot.add(k); pages[k].screenshot(path=f"shots/{name}-{k}.png")
        pages["desktop"].wait_for_timeout(80)
    for x in lines: print("  ",*x)
    for k in("desktop","phone"): r=rows[k]; want(r["t"]==r["total"],f"{k} stops at the end after {r['total']/1000}s"); want(pages[k].locator(".bar button").inner_text()=="再看一次",k+" offers to start again")
    c=pages["calm"]; r=c.evaluate(S); want(r["t"]==calm0["t"]==0,"stills do not start by themselves"); names=c.locator(".scenes button").all_inner_texts()
    for i,n in enumerate(names): c.locator(".scenes button").nth(i).click(); c.wait_for_timeout(500); r=c.evaluate(S); want(r["scene"]==n and r["line"]!="","still of "+n+": "+r["line"])
    c.screenshot(path=f"shots/{name}-calm.png")
    d=pages["desktop"]; d.locator(".scenes button").nth(1).click(); d.wait_for_timeout(600); want(d.evaluate(S)["scene"]==names[1] and d.evaluate(S)["t"]<rows["desktop"]["total"],"a scene can be picked after the end")
    d.locator(".message button").click(); d.wait_for_timeout(300); want("已複製連結" in d.locator(".message").inner_text() or d.locator(".link input").count()==1,"the link can be copied"); d.goto(U+"not-finished"); d.wait_for_selector(".message"); d.wait_for_timeout(500); want("播完後才看得到" in d.locator(".message").inner_text(),"an unfinished match tells nothing")
    v={k:str(pages[k].video.path()) for k in("desktop","phone")}; [g.context.close() for g in pages.values()]; json.dump(v,open(f"rec/{name}.json","w"))
print("problems",bad)
