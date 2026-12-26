"""Fireworks over the front page: they are seen, leave the signs free, and end. check_fireworks.py ENGINE PORT night|day"""
import datetime as d,json,re,sys
from playwright.sync_api import sync_playwright
eng,port,sky=sys.argv[1:4]; U=f"http://127.0.0.1:{port}"; bad=[]
def ok(name,good,seen=""):
    print("ok  " if good else "FAIL",name,seen); good or bad.append(name)
# The page takes the time of day from the server, so every time that it is told is moved: 4 in the morning UTC is noon in Taiwan.
real=d.datetime.now(d.timezone.utc); SHIFT=real.replace(hour=4 if sky=="day" else 13,minute=0)-real
STAMP=re.compile(r"\d{4}-\d\d-\d\dT[\d:.]+(?:\+00:00|Z)")
moved=lambda text:STAMP.sub(lambda m:(d.datetime.fromisoformat(m[0].replace("Z","+00:00"))+SHIFT).isoformat(),text)
LIT="()=>{const c=document.querySelector('.pano-show');if(!c||!c.width)return 0;const p=c.getContext('2d').getImageData(0,0,c.width,c.height).data;let n=0;for(let i=0;i<p.length;i+=40)if(p[i]>200&&p[i+3]>200)n++;return n}"
with sync_playwright() as p:
    b=getattr(p,eng).launch()
    for name,w,h,k in (("early",1000,800,{}),("wide",1440,900,{}),("phone",390,664,dict(has_touch=True,device_scale_factor=2)),("calm",1280,800,dict(reduced_motion="reduce"))):
        g=b.new_context(viewport={"width":w,"height":h},**k).new_page(); g.on("pageerror",lambda e:bad.append(str(e)))
        start=[None]
        def live(r):
            a=r.fetch(); body=json.loads(moved(a.text())); now=d.datetime.fromisoformat(body["now"].replace("Z","+00:00")); start[0]=start[0] or now-d.timedelta(seconds=-2 if name=="early" else 46)
            until=start[0]+d.timedelta(seconds=60); body["fireworks"]=dict(since=start[0].isoformat(),until=until.isoformat()) if now<until else None; r.fulfill(json=body)
        g.route(re.compile(r"/api/live$"),live)
        g.route(re.compile(r"/api/live/"),lambda r:(lambda a:r.fulfill(status=a.status,content_type="application/json",body=moved(a.text())))(r.fetch()))
        g.goto(U+"/"); g.wait_for_selector(".pano-map img.ready"); g.wait_for_selector(".pano-show"); g.wait_for_timeout(3000)
        if name=="early":  # told of the show two seconds before it begins
            g.wait_for_timeout(2500); lit=g.evaluate(LIT); ok("early is seen all the same",lit>20,lit); g.context.close(); continue
        lit=g.evaluate(LIT); ok(name+" sparks in the sky",lit>20,lit)
        free=g.evaluate("()=>[...document.querySelectorAll('a.pano-sign')].map(a=>{const r=a.getBoundingClientRect();return a.contains(document.elementFromPoint(r.left+r.width/2,r.top+r.height/2))})"); ok(name+" signs can be clicked",bool(free) and all(free),free)
        g.screenshot(path=f"shots/fireworks-{name}-{sky}-{eng}-1.png"); g.wait_for_timeout(3500); g.screenshot(path=f"shots/fireworks-{name}-{sky}-{eng}-2.png")
        try: g.wait_for_selector(".pano-show",state="detached",timeout=20000); ended=True
        except Exception: ended=False
        ok(name+" ends",ended); g.context.close()
    b.close()
print("FAILED",bad) if bad else print("all ok"); sys.exit(bool(bad))
