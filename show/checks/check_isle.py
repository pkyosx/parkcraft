"""The island: every viewer sees the same places, speech is complete and covers nothing important, tables open the small window."""
import sys,glob,json,time,datetime as d,urllib.request as u
from playwright.sync_api import sync_playwright
eng,port,secs=sys.argv[1],sys.argv[2],float(sys.argv[3]); U=f"http://127.0.0.1:{port}"
get=lambda p:json.load(u.urlopen(U+p)); ts=lambda s:d.datetime.fromisoformat(s).timestamp()
LOOK="""()=>{const w=document.querySelector('.world').getBoundingClientRect(),r=e=>{const q=e.getBoundingClientRect();return [q.left,q.top,q.right,q.bottom]},hit=(a,b)=>Math.max(0,Math.min(a[2],b[2])-Math.max(a[0],b[0]))*Math.max(0,Math.min(a[3],b[3])-Math.max(a[1],b[1]));
const says=[...document.querySelectorAll('.say')],bad=[];const twice=[...document.querySelectorAll('.world > .tag small')].map(e=>e.textContent).filter(n=>[...document.querySelectorAll('.who-is b')].some(e=>e.textContent===n));if(twice.length)bad.push('twice '+twice);for(const s of says){const a=r(s);if(a[0]<w.left-1||a[2]>w.right+1||a[1]<w.top-1)bad.push('outside|'+s.textContent);if(s.scrollHeight>s.clientHeight+2)bad.push('too small|'+s.textContent);for(const t of says)if(t!==s&&hit(a,r(t))>4)bad.push('bubble|'+s.textContent);for(const t of document.querySelectorAll('.world b:not(.walk b)'))if(hit(a,r(t))>r(t).reduce((x,y,i)=>x,0)*0+.35*(r(t)[2]-r(t)[0])*(r(t)[3]-r(t)[1]))bad.push('name '+t.textContent+'|'+s.textContent);for(const t of document.querySelectorAll('button.table')){const q=r(t),y=q[1]+(q[3]-q[1])*.35;if(hit(a,[q[0]+10,y,q[2]-10,q[3]-20])>60)bad.push('board|'+s.textContent)}}
return {who:Object.fromEntries([...document.querySelectorAll('.who-is')].map(e=>[e.querySelector('b').textContent,[parseFloat(e.style.left)*19.2,parseFloat(e.style.top)*11.3]])),says:says.map(s=>[s.className,s.querySelector('small').textContent,s.lastChild.textContent]),bad,over:document.documentElement.scrollWidth-innerWidth}}"""
with sync_playwright() as p:
    b=getattr(p,eng).launch(); errors=[]
    def page(w,h,path="/island/reversi",**k):
        g=b.new_context(viewport={"width":w,"height":h},**k).new_page(); g.set_default_timeout(6000); g.on("pageerror",lambda e:errors.append(str(e))); g.on("dialog",lambda x:errors.append("dialog")); g.goto(U+path); return g
    a=page(1280,900); m=page(390,844,has_touch=True); a.wait_for_selector(".world"); m.wait_for_selector(".world"); late=None
    cover={}; heard={}; asked={}; apart=0; samples=0; walked=set(); before={}; t=time.time(); n=0; delay=get("/api/live")["delay_ms"]/1000
    while time.time()-t<secs:
        n+=1
        if n%12==1:
            for s in get("/api/islands/reversi")["speech"]: asked[s["id"]]=s
        if not late and time.time()-t>secs/2: late=page(1280,900); late.wait_for_selector(".who-is")
        S=[g.evaluate(LOOK) for g in ([a,m]+([late] if late else []))]
        for s in S:
            for x in s["bad"]:
                cover[x]=cover.get(x,0)+1
                if cover[x]==3: a.screenshot(path=f"shots/isle-cover-{eng}.png")
            if s["over"]: errors.append("overflow")
        for c,title,text in S[0]["says"]: heard.setdefault((title,text),c)
        for k,v in S[0]["who"].items():
            if k in before and before[k]!=v: walked.add(k)
        before=S[0]["who"]
        if late and n%5==0:
            x,y=S[0]["who"],S[2]["who"]; samples+=1
            apart=max([apart]+[max(abs(x[k][0]-y[k][0]),abs(x[k][1]-y[k][1])) for k in x if k in y])
        a.wait_for_timeout(110)
    who={r["id"]:r["name"] for r in get("/api/islands/reversi")["residents"]}; end=time.time(); missing=[]
    for s in asked.values():
        at=ts(s["t"])+delay
        if t+1<at<end-1.5:
            title=f"悄悄話 · {who[s['by']]} → {who[s['to']]}" if s["kind"]=="whisper" else who[s["by"]]
            if (title,s["text"]) not in heard: missing.append((title,s["text"]))
    print(eng,"heard",len(heard),"whispers",sum("whisper" in c for c in heard.values()),"missing",missing,"walked",len(walked)); print("covered (samples of",n*2,"):",sorted(cover.items(),key=lambda x:-x[1])[:8]); print("late viewer: largest gap",round(apart,1),"units over",samples,"samples; pages are read one after another, check_sync.py is exact")
    for g,name in ((a,"desktop"),(m,"phone")):
        T=g.locator("button.table"); first,second=T.nth(0).get_attribute("aria-label"),T.nth(1).get_attribute("aria-label"); mini=lambda:g.locator(".mini-open").get_attribute("aria-label")
        T.nth(0).focus(); g.keyboard.press("Enter"); g.wait_for_selector(".mini"); one=mini(); assert g.locator(".world").count()==1
        T.nth(1).focus(); g.keyboard.press("Enter"); g.wait_for_timeout(400); two=mini(); assert one!=two and g.locator(".mini").count()==1,(one,two)
        assert all(x in two for x in second.split("：")[1].split("，")[0].split(" 對 ")),(two,second)
        g.screenshot(path=f"shots/isle-mini-{eng}-{name}.png")
        g.locator(".mini-open").click(); g.wait_for_selector(".stage"); assert "/reversi?table=" in g.url and g.locator(".mini").count()==0; g.screenshot(path=f"shots/isle-big-{eng}-{name}.png")
        g.go_back(); g.wait_for_selector(".world"); g.wait_for_selector(".mini"); assert mini()==two
        w=g.locator(".who-is").first; w.focus(); g.keyboard.press("Enter"); g.wait_for_selector(".card"); card=g.locator(".card").inner_text().replace("\n"," / "); g.keyboard.press("Escape"); assert g.locator(".card").count()==0; print(name,"ok |",two,"|",card)
    r=page(1280,900,reduced_motion="reduce"); r.wait_for_selector(".who-is"); pts={(round(x["cell"]=="" or 0),0) for x in []}; x1=r.evaluate(LOOK)["who"]; r.wait_for_timeout(700); print("reduced motion: moved between points only" if r.locator(".who-is.walk").count()==0 else "reduced motion: WALKING")
    print("scripts in names:",a.evaluate("document.querySelectorAll('.world img,.world script,.card img,.heard img').length"),"errors",sorted(set(errors)))
