"""A whole battle on both layouts: the score never runs ahead, and frames per second. usage: check_armies.py ENGINE PORT GAME [SECONDS] [EXECUTABLE]"""
import json,sys,time
from playwright.sync_api import sync_playwright
eng,port,mid=sys.argv[1:4]; long=float(sys.argv[4]) if len(sys.argv)>4 else 40; exe=sys.argv[5] if len(sys.argv)>5 else None
U=f"http://127.0.0.1:{port}/armies"; G=json.load(open(f"games/{mid}.json"))["events"]
J="()=>{const m=document.querySelector('.move');return {step:+m.dataset.step,frame:+m.dataset.frame,label:document.querySelector('.armies canvas').getAttribute('aria-label'),ov:document.documentElement.scrollWidth-innerWidth}}"
FPS="(seconds)=>new Promise(done=>{let n=0,start=0;const loop=t=>{start||=t;if(t-start>seconds*1000)return done(n/((t-start)/1000));n++;requestAnimationFrame(loop)};requestAnimationFrame(loop)})"
with sync_playwright() as p:
    b=getattr(p,eng).launch(executable_path=exe); bad=0; seen=set(); P=[]
    for w,h in ((1280,860),(390,844)):
        g=b.new_context(viewport={"width":w,"height":h},device_scale_factor=2 if w<500 else 1).new_page(); g.on("pageerror",lambda e:print("ERR",e)); g.goto(U); g.wait_for_selector(".armies canvas"); P.append(g)
    t=time.time()
    while time.time()-t<long:
        for g in P:
            s=g.evaluate(J); k=s["step"]; e=G[k] if k>=0 else None
            if s["ov"]>0: bad+=1; print("overflow",s["ov"])
            if not e or not e.get("round"): continue
            shown=e if s["frame"]>=123 else G[k-1]; a,c=shown["position"]["points"]; seen.add(k)
            if shown.get("round") and f"珊瑚隊 {a} 分，海浪隊 {c} 分" not in s["label"]: bad+=1; print(k,s["frame"],s["label"])
        P[0].wait_for_timeout(150)
    for g,name in zip(P,("1280","390")):
        for other in P: other.bring_to_front() if other is g else None
        print(name,"frames per second",round(g.evaluate(FPS,6),1)); g.screenshot(path=f"shots/armies-{eng}-{name}.png")
    print("rounds checked",len(seen),"problems",bad)
