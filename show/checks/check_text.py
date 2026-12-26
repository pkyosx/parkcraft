"""A whole match: the status line never covers a plate, the host or a robot's name and stays on one line; the speech bubble is never visible without words."""
import sys,glob,time
from playwright.sync_api import sync_playwright
eng,port,game,secs=sys.argv[1],sys.argv[2],sys.argv[3],float(sys.argv[4])
WATCH="""()=>{window.R={n:0,cover:[],wrap:[],empty:0,fades:0,tall:0};const look=()=>{const s=document.querySelector('.stage .status'),b=document.querySelector('.stage .bubble');if(s&&b){R.n++;const r=s.getBoundingClientRect(),c=getComputedStyle(s),lines=Math.round((s.offsetHeight-parseFloat(c.paddingTop)-parseFloat(c.paddingBottom))/(parseFloat(c.lineHeight)||parseFloat(c.fontSize)*1.45));if(lines>1&&!R.wrap.includes(s.textContent))R.wrap.push(s.textContent);
const g=getComputedStyle(b),seen=g.visibility!=='hidden'&&+g.opacity>0.01;if(seen&&!b.textContent)R.empty++;if(seen&&+g.opacity<.99)R.fades++;
for(const e of document.querySelectorAll('.stage .plate,.stage .host svg'+(seen?',.stage .bubble':''))){const q=e.getBoundingClientRect();if(q.left<r.right&&r.left<q.right&&q.top<r.bottom&&r.top<q.bottom){const k=(e.className.baseVal??e.className)+'|'+s.textContent;if(!R.cover.includes(k))R.cover.push(k)}}}requestAnimationFrame(look)};look()}"""
with sync_playwright() as p:
    b=getattr(p,eng).launch()
    P=[]
    for w,h in ((1920,1080),(1280,860),(900,760),(390,844)):
        g=b.new_page(viewport={"width":w,"height":h}); g.on("pageerror",lambda e:print("ERR",e)); g.goto(f"http://127.0.0.1:{port}/{game}"); g.wait_for_selector(".status"); g.evaluate(WATCH); P.append((w,g))
    t=time.time(); shot=False
    while time.time()-t<secs:
        P[1][1].wait_for_timeout(100)
        if not shot and "收下" in P[1][1].locator(".status").inner_text():
            shot=True
            for w,g in P: g.screenshot(path=f"shots/text-{game}-{eng}-{w}.png")
    for w,g in P: r=g.evaluate("R"); print(eng,game,w,"kind",g.locator(".bar p").inner_text(),"frames",r["n"],"covered",r["cover"][:4],"wrapped",r["wrap"][:4],"empty bubble",r["empty"],"fading frames",r["fades"])
