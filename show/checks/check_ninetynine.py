"""Every step of a game of ninety-nine on both layouts and with motion reduced, against the source record.
python check_ninetynine.py chromium PORT ninetynine-1"""
import json,sys,time
from pathlib import Path
from playwright.sync_api import sync_playwright
eng,port,name=sys.argv[1:4]; U=f"http://127.0.0.1:{port}/ninetynine"
G=json.loads((Path(__file__).resolve().parent.parent/f"games/{name}.json").read_text())["events"]
READ="""()=>{const q=s=>document.querySelector(s),b=q('.stage svg[aria-label^=九九]'),m=q('.move');return {step:+m.dataset.step,frame:+m.dataset.frame,
total:+b.querySelector('[data-total]').dataset.total,shown:b.querySelector('[data-total] text').textContent,left:+b.querySelector('[data-left]').dataset.left,way:+b.querySelector('[data-direction]').dataset.direction,
card:b.querySelector('[data-card]')?.dataset.card,open:[...b.querySelectorAll('[data-open] text')].map(e=>e.textContent),hands:[1,2,3,4].map(s=>b.querySelectorAll(`[data-hand="${s}"] > g > g`).length),
places:['bottom','left','top','right'].map(p=>+(q('.plate.'+p+' b')?.textContent??0)),line:q('.bubble:not(.quiet)')?.textContent??'',fits:document.querySelector('[data-fits]')?.dataset.fits??'',over:document.documentElement.scrollWidth-innerWidth}}"""
def wrong(s,last):
    e=G[s["step"]]; p=e["position"]; bad=[]; settled=s["frame"]>=(84 if e["action"]=="out" else 20)
    if s["over"]>0: bad.append("overflow")
    if s["step"]<len(G)-1 and ("獲勝" in s["line"] or 1 in s["places"]): bad.append("the end is given away")
    if e["action"]=="out" and 12<=s["frame"]<=70 and "出局" not in s["line"]: bad.append(("nobody says who is out",s["line"]))
    if not settled or s["step"]<1: return bad
    if [s["total"],int(s["shown"]),s["left"],s["way"]]!=[p["total"],p["total"],p["draw_left"],p["direction"]]: bad.append(("count",s["total"],s["left"],s["way"]))
    if s["hands"]!=p["card_counts"]: bad.append(("hands",s["hands"]))
    if e["action"]=="play" and s["card"]!=e["card"]: bad.append(("card",s["card"],e["card"]))
    fits=dict(x.rsplit("x",1) for x in s["fits"].split()); helping=sum(int(n) for r,n in fits.items() if r not in "A2")
    if e["action"]=="play" and p["total"]>=97 and s["step"]<len(G)-1:
        if helping!=p["power_left"] or "A" in fits and p["total"]>98 or "2" in fits and p["total"]>97: bad.append(("cards that fit",p["total"],p["power_left"],s["fits"]))
    elif s["fits"]: bad.append(("cards that fit, too early",s["fits"]))
    places=[0]*4
    for n,o in enumerate(p["outs"]): places[o["seat"]-1]=4-n
    if [x if x>1 else 0 for x in s["places"]]!=places: bad.append(("places",s["places"],places))
    return bad
with sync_playwright() as p:
    b=getattr(p,eng).launch()
    def page(w,h,**k):
        g=b.new_context(viewport={"width":w,"height":h},**k).new_page(); g.on("pageerror",lambda e:print("ERR",e)); g.goto(U); g.wait_for_selector("[data-total]"); return g
    pages={"wide":page(1280,860),"phone":page(390,844),"narrow":page(360,740)}; calm=page(390,844,reduced_motion="reduce"); held=calm.evaluate(READ)["step"]
    seen={k:set() for k in pages}; problems=0; opened=0; lines=[]; end=time.time()+float(sys.argv[4] if len(sys.argv)>4 else 75)
    while time.time()<end:
        for k,g in pages.items():
            s=g.evaluate(READ); bad=wrong(s,seen[k]); seen[k].add(s["step"]); opened+=len(s["open"])==5
            if bad: problems+=1; print(k,s["step"],s["frame"],bad) if problems<9 else None
            if k=="wide" and s["line"] and (not lines or lines[-1][1]!=s["line"]): lines.append((s["step"],s["line"]))
        if max(seen["wide"])==len(G)-1 and "獲勝" in lines[-1][1]: break
        pages["wide"].wait_for_timeout(40)
    print(eng,"steps",{k:len(v) for k,v in seen.items()},"of",len(G),"problems",problems,"open hands seen",opened,"motion reduced holds",calm.evaluate(READ)["step"]==held); print("\n".join(f"{n:3} {x}" for n,x in lines))
