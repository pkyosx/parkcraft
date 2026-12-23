"""Two pages opened at different moments, read at the same instant: how far apart in time is what they show?"""
import sys,glob,json
from playwright.sync_api import sync_playwright
eng,port=sys.argv[1:3]
# both pages live in one tab as frames, so one script reads them in the same frame
READ="""()=>{const f=[...document.querySelectorAll('iframe')].map(x=>x.contentDocument);const w=f.map(d=>Object.fromEntries([...d.querySelectorAll('.who-is')].map(e=>[e.querySelector('b').textContent,[parseFloat(e.style.left)*19.2,parseFloat(e.style.top)*11.3]])));let m=0,who='';for(const k in w[0])if(w[1][k]){const g=Math.hypot(w[0][k][0]-w[1][k][0],w[0][k][1]-w[1][k][1]);if(g>m){m=g;who=k}}return [m,who,Object.keys(w[0]).length,Object.keys(w[1]).length]}"""
with sync_playwright() as p:
    b=getattr(p,eng).launch()
    g=b.new_page(viewport={"width":1300,"height":900}); U=f"http://127.0.0.1:{port}"; g.goto(U+"/OFL-NotoSansTC.txt"); g.evaluate("document.body.innerHTML=''"); add=lambda:g.evaluate("()=>{const f=document.createElement('iframe');f.src='/island/reversi';f.style.cssText='width:1240px;height:440px';document.body.append(f)}")
    add(); g.wait_for_timeout(5000); gaps=[]
    for turn in range(6):
        add(); first=None
        for _ in range(45):
            r=g.evaluate(READ) if g.evaluate("document.querySelectorAll('iframe').length")==2 else [0,"",0,0]
            if r[3]: first=r[0] if first is None else first; gaps.append((round(r[0],1),r[1],turn))
            g.wait_for_timeout(100)
        print("late page",turn,"first picture off by",round(first or 0,1)); g.evaluate("document.querySelectorAll('iframe')[1].remove()")
    gaps.sort(reverse=True); print(eng,"samples",len(gaps),"median",gaps[len(gaps)//2][0],"p99",gaps[len(gaps)//100][0],"largest",gaps[:4],"(72 units = 1 second of walking)")
