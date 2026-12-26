"""From the end of one match over the introduction into the next: PORT=.. python check_intro.py PATH NAME ENGINE. Needs NOTICE=24 and a late start step."""
import glob,json,os,re,sys,time
from playwright.sync_api import sync_playwright
path,name,eng=sys.argv[1:4]; U="http://127.0.0.1:"+os.environ["PORT"]+"/"+path; bad=0
def want(ok,what):
    global bad; bad+=not ok; print("ok " if ok else "BAD",what)
S="""()=>{const i=document.querySelector('.prologue'),m=document.querySelector('.move');return{left:i?+i.dataset.left:null,step:m?+m.dataset.step:null,count:document.querySelector('.count-down')?.textContent??'',line:document.querySelector('.bubble:not(.quiet)')?.textContent??'',buttons:document.querySelectorAll('.guess button').length,over:document.documentElement.scrollWidth-innerWidth,hidden:(e=>{if(!e)return false;const b=e.getBoundingClientRect();return document.elementFromPoint(b.x+b.width/2,b.y+b.height/2)!==e&&b.y<innerHeight-80})(document.querySelector('.count-down')),cut:[...document.querySelectorAll('.small .plate')].some(e=>[...e.querySelectorAll('b,dt,dd,strong')].some(c=>c.getBoundingClientRect().right>e.getBoundingClientRect().right+1)),last:(e=>e&&{text:e.textContent,tall:e.offsetHeight,below:e.getBoundingClientRect().top>=document.querySelector('.stage').getBoundingClientRect().bottom})(document.querySelector('.former')),empty:/目前沒有比賽/.test(document.body.innerText)}}"""
with sync_playwright() as p:
    o={"executable_path":glob.glob(os.path.expanduser("~/Library/Caches/ms-playwright/chromium-1260/**/MacOS/*"),recursive=True)[0]} if eng=="chromium" else {}
    b=getattr(p,eng).launch(**o); pages={}
    for k,w,h,extra in(("desktop",1280,900,{}),("phone",390,844,{}),("calm",390,844,dict(reduced_motion="reduce"))):
        size=dict(width=w,height=h); c=b.new_context(viewport=size,extra_http_headers={"X-Test-Viewer":k},**extra,**({} if k=="calm" else dict(record_video_dir="rec",record_video_size=size))); g=c.new_page(); g.on("pageerror",lambda e:want(False,str(e))); g.goto(U); g.wait_for_selector(".status"); pages[k]=g
    pages["calm"].locator(".bar button:not([hidden], .hands)").click(); t=time.time(); rows={k:[] for k in pages}; shots=set(); chosen=False
    while time.time()-t<62:
        for k,g in pages.items():
            s=g.evaluate(S); s["t"]=round(time.time()-t,1); rows[k].append(s)
            if s["left"] is not None and k=="desktop" and not chosen and s["buttons"]: chosen=True; g.locator(".guess button").first.click()
            for tag,ok in(("talk",s["left"] and 10<s["left"]<16),("count",s["count"]=="3")):
                if ok and (tag,k) not in shots: shots.add((tag,k)); g.screenshot(path=f"shots/{name}-{tag}-{k}.png")
        if rows["desktop"][-1]["step"] is not None and any(r["left"] is not None for r in rows["desktop"]) and rows["desktop"][-1]["step"]>=2: break
        pages["desktop"].wait_for_timeout(60)
    for k,r in rows.items():
        intro=[x for x in r if x["left"] is not None]; want(len(intro)>0,k+" introduces the next match"); counts=[]; [counts.append(x["count"]) for x in intro if x["count"] and x["count"] not in counts]; want(counts==list("54321"),f"{k} counts {counts}")
        want(all(not x["buttons"] for x in intro if x["left"]<=0),k+" locks the guess with the countdown"); want(not any(x["empty"] for x in r),k+" never shows an empty table"); want(max(x["over"] for x in r)<=0,k+" no sideways scrolling"); want(not any(r["hidden"] for r in rows[k]),k+" shows the countdown in front"); want(not any(r["cut"] for r in rows[k]),k+" keeps the numbers inside their cards")
        want(all(x["last"]["text"].startswith("上一場：") and x["last"]["below"] for x in intro),k+" tells the last result, below the table"); want(len({x["last"]["tall"] for x in intro})<=1,k+" keeps its height"); want(not any(x["last"] for x in r if x["left"] is None),k+" tells it only between two matches")
        gap=[x["t"] for x in r if x["left"] is not None and x["left"]<=0]; print("  ",k,"seconds from lock to the match",round(gap[-1]-gap[0],1) if gap else 0)
    seen=[]
    for x in rows["desktop"]:
        if x["line"] and (not seen or seen[-1][1]!=x["line"]): seen.append((x["left"],x["line"]))
    for x in seen: print("  ",*x)
    want("你猜" in pages["desktop"].locator(".guess").first.inner_text(),"the guess is still shown in the match")
    v={k:str(pages[k].video.path()) for k in("desktop","phone")}; [g.context.close() for g in pages.values()]; json.dump(v,open(f"rec/{name}.json","w"))
print("problems",bad)
