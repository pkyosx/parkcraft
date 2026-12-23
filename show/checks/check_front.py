"""Front page panorama: signs, scores, zooming, dragging, scrolling and layout. check_front.py ENGINE PORT layout|desktop|phone|night|dusk|day|christmas"""
import os,re,sys
from playwright.sync_api import sync_playwright
shut=os.environ.get("CLOSED","snow,market").split(","); eng,port=sys.argv[1:3]; part=sys.argv[3]; sky=part if part in ("night","dusk","day","christmas") else None; U=f"http://127.0.0.1:{port}"; bad=[]
def ok(name,good,seen=""):
    print("ok  " if good else "FAIL",name,seen); good or bad.append(name)
STATE="""()=>{const v=document.querySelector('.pano-view').getBoundingClientRect(),m=document.querySelector('.pano-map').getBoundingClientRect();return {k:m.width,x:m.left-v.left,y:m.top-v.top,covers:m.left<=v.left+1&&m.top<=v.top+1&&m.right>=v.right-1&&m.bottom>=v.bottom-1,view:[v.left,v.top,v.width,v.height],near:document.querySelector('.pano').hasAttribute('data-near'),scroll:scrollY,wide:document.documentElement.scrollWidth-innerWidth}}"""
SIGNS="()=>[...document.querySelectorAll('.pano-sign')].map(a=>{const r=a.getBoundingClientRect();return {to:a.getAttribute('href'),text:a.innerText.replace(/\\s+/g,' '),x:r.left+r.width/2,y:r.bottom,w:r.width,h:r.height,left:r.left,right:r.right,top:r.top}})"
with sync_playwright() as p:
    b=getattr(p,eng).launch()
    def page(w,h,**k):
        g=b.new_context(viewport={"width":w,"height":h},**k).new_page(); g.on("pageerror",lambda e:bad.append(str(e)))
        g.on("console",lambda m:m.type=="error" and bad.append(m.text))
        if sky: g.route(re.compile(r"/art/park-(tall|wide)-\w+\.webp"),lambda r:r.fulfill(path=re.sub(r".*/park-(tall|wide)-\w+\.webp",rf"../web/art/park-\1-{sky}.webp",r.request.url),content_type="image/webp"))
        g.goto(U+"/"); g.wait_for_selector(".pano-map img.ready"); g.wait_for_selector(".pano-sign span span"); g.wait_for_timeout(1200); return g
    def settled(g,near,least=0):
        import time; start=time.time()
        try: g.wait_for_function("([near,least])=>{const m=document.querySelector('.pano-map'),k=m.getBoundingClientRect().width/document.querySelector('.pano-view').clientWidth;return near?k>1.01&&k>=least:k<1.001}",arg=[near,least],timeout=5000); return True,round(time.time()-start,2)
        except Exception: return False,g.evaluate("document.activeElement.className")
    plus=lambda g,least,tap=False:((lambda e:e.tap() if tap else e.click())(g.get_by_label("拉近",exact=True)),settled(g,True,least))[1]
    minus=lambda g,tap=False:(lambda e:e.tap() if tap else e.click())(g.get_by_label("拉遠",exact=True))
    sizes={"1440x900":(1440,900,{}),"1280x1000":(1280,1000,{}),"390x664":(390,664,dict(has_touch=True,is_mobile=True,device_scale_factor=2) if eng=="chromium" else dict(has_touch=True)),"360x640":(360,640,dict(has_touch=True)),"820x1180":(820,1180,{}),"844x390":(844,390,dict(has_touch=True)),"1920x950":(1920,950,{}),"1366x650":(1366,650,{}),"calm":(1280,800,dict(reduced_motion="reduce"))}
    if part=="desktop": sizes={"1440x900":sizes["1440x900"]}
    if part=="phone": sizes={"390x664":sizes["390x664"]}
    if sky: sizes={k:sizes[k] for k in ("1440x900","390x664")}
    for name,(w,h,k) in sizes.items():
        g=page(w,h,**k); s=g.evaluate(STATE); signs=g.evaluate(SIGNS)
        ok(name+" fills the width without gaps",s["covers"] and s["view"][0]<1 and s["view"][2]>=w-16 and s["wide"]<=0,(s["view"],s["wide"]))
        ok(name+" signs on screen",len(signs)==2 and all(t["left"]>=0 and t["right"]<=w and t["top"]>=s["view"][1] and t["y"]<=h for t in signs),[(t["text"],round(t["x"]),round(t["top"]),round(t["w"]),round(t["h"])) for t in signs])
        places=g.evaluate(SIGNS.replace(".pano-sign",".pano-place")); clash=[(a["text"],c["text"]) for a in places for c in signs+places if a is not c and a["left"]<c["right"] and c["left"]<a["right"] and a["top"]<c["y"] and c["top"]<a["y"]]
        ok(name+" snow and market signs on screen and free",[(t["text"],t["to"]) for t in places]==[(n+" 準備中",None) if i in shut else (n,"/island/"+i) for i,n in (("snow","雪人島"),("market","夜市島"))] and not clash and all(t["left"]>=0 and t["right"]<=w and t["top"]>=s["view"][1] and t["y"]<=s["view"][1]+s["view"][3]+1 for t in places),(clash,[(t["text"],round(t["x"]),round(t["top"]),round(t["w"]),round(t["h"])) for t in places]))
        over=g.evaluate("()=>{const box=e=>e.getBoundingClientRect(),hit=(a,b)=>a.left<b.right&&b.left<a.right&&a.top<b.bottom&&b.top<a.bottom,all=q=>[...document.querySelectorAll(q)];return all('.pano-zoom button,.pano-here').flatMap(a=>all('.pano-sign,.pano-place').filter(b=>hit(box(a),box(b))).map(b=>[a.innerText,b.innerText]))}"); ok(name+" buttons and head count leave the signs free",g.locator(".pano-here").count()==1 and not over,over)
        first=g.evaluate("document.querySelector('.intro').getBoundingClientRect().top"); ok(name+" more is visible below",first<h-20,round(first))
        g.screenshot(path=f"shots/front-{name}-{sky or 'now'}{'' if 'snow' in shut else '-open'}-{eng}.png"); 
        if not sky and name in ("1440x900","390x664"): g.screenshot(path=f"shots/front-{name}-full-{eng}.png",full_page=True)
        if sky or part=="layout": g.context.close(); continue
        if name=="1440x900":
            g.mouse.move(700,400); g.mouse.wheel(0,300); g.wait_for_timeout(500); t=g.evaluate(STATE); ok("wheel down scrolls the page",t["scroll"]>0 and not t["near"],t["scroll"])
            g.mouse.wheel(0,-900); g.wait_for_timeout(500); t=g.evaluate(STATE); ok("wheel up returns to the top first",t["scroll"]==0 and not t["near"],t["scroll"])
            a=g.evaluate(SIGNS)[0]; g.mouse.move(a["x"],a["y"]+4)
            for _ in range(4): g.mouse.wheel(0,-120); g.wait_for_timeout(40)
            g.wait_for_timeout(300); t=g.evaluate(STATE); z=g.evaluate(SIGNS)[0]
            ok("wheel up zooms at the pointer, sign stays on its island",t["near"] and t["covers"] and abs(z["x"]-a["x"])<6 and abs(z["y"]-a["y"])<8,(round(t["k"]),round(z["x"]-a["x"],1),round(z["y"]-a["y"],1)))
            g.mouse.move(700,500); g.mouse.down(); g.mouse.move(620,470,steps=6); g.mouse.up(); q=g.evaluate(SIGNS)[0]; u=g.evaluate(STATE)
            ok("drag moves picture and sign together",abs((u["x"]-t["x"])-(q["x"]-z["x"]))<2 and u["x"]<t["x"]-20,(round(u["x"]-t["x"]),round(q["x"]-z["x"])))
            for dx,dy in ((3000,3000),(-6000,-6000)):
                g.mouse.move(700,450); g.mouse.down(); g.mouse.move(700+dx,450+dy,steps=5); g.mouse.up(); ok(f"no gap after dragging {dx}",g.evaluate(STATE)["covers"])
            g.keyboard.press("0"); r=settled(g,False); ok("0 shows everything",r[0],r[1])
            box=g.locator(".pano-view"); box.focus(); g.keyboard.press("+"); settled(g,True,1.49); t=g.evaluate(STATE); g.keyboard.press("ArrowRight"); u=g.evaluate(STATE); ok("keyboard zooms and moves",t["near"] and u["x"]<t["x"]-20)
            g.keyboard.press("Escape"); r=settled(g,False); ok("Escape goes back",r[0],r[1])
            for least in (1.49,2.24,2.99): r=plus(g,least)
            t=g.evaluate(STATE); ok("plus stops at three times",r[0] and t["covers"] and g.get_by_label("拉近",exact=True).get_attribute("aria-disabled")=="true",round(t["k"]/s["k"],2))
            for _ in range(2): minus(g); g.wait_for_timeout(450)
            minus(g); r=settled(g,False); t=g.evaluate(STATE); ok("minus returns to the first view",r[0] and abs(t["y"]-s["y"])<2)
            # dragging that starts on a sign must not open the match
            a=g.evaluate(SIGNS)[0]; g.mouse.move(a["x"],a["y"]-15); g.mouse.down(); g.mouse.move(a["x"]+60,a["y"]+10,steps=5); g.mouse.up(); ok("drag from a sign stays here",g.url.rstrip("/")==U)
            same=diff=0; other=b.new_context(viewport={"width":1280,"height":900}).new_page(); other.goto(U+a["to"]); other.wait_for_selector(".plate.seat-1 b"); other.wait_for_timeout(1500); seen=set()
            read=lambda:other.evaluate("()=>[1,2].map(n=>+document.querySelector(`.plate.seat-${n} b`)?.textContent)")
            for _ in range(60):
                x=read(); y=[int(n) for n in re.findall(r"\d+",g.evaluate(SIGNS)[0]["text"])]; z=read()
                if x==z: same+=x==y; diff+=x!=y; seen.add(tuple(x))
                g.wait_for_timeout(150)
            ok("sign shows the score the player shows",same>30 and diff<=2 and len(seen)>1,(same,diff,len(seen))); other.context.close()
            g.locator(".pano-sign").first.click(); g.wait_for_selector(".show"); ok("sign opens the match",a["to"] in g.url,g.url)
            g.go_back(); g.wait_for_selector(".pano-sign span span"); t=g.evaluate(STATE); ok("back shows the whole panorama at the top",t["scroll"]==0 and t["covers"] and t["view"][0]<1 and t["view"][2]>=w-1 and t["wide"]<=0,t["view"])
            FREE="s=>{const r=document.querySelector(s).getBoundingClientRect(),e=document.elementFromPoint(r.left+r.width/2,r.top+r.height/2);return !e.closest('.mini')}"
            for corner in range(4): ok("small window "+g.locator(".mini").get_attribute("data-corner")+" leaves the controls free",g.evaluate(FREE,".pano-zoom") and g.evaluate(FREE,".pano-here")); g.locator(".mini-move").click(); g.wait_for_timeout(150)
            g.screenshot(path=f"shots/front-mini-{eng}.png")
        if name=="390x664":
            ok("page scroll left to the browser",g.evaluate("getComputedStyle(document.querySelector('.pano-view')).touchAction")=="pan-y")
            if eng=="chromium":
                c=g.context.new_cdp_session(g); T=lambda kind,pts:c.send("Input.dispatchTouchEvent",dict(type=kind,touchPoints=[dict(x=x,y=y,id=i) for i,(x,y) in enumerate(pts)]))
                T("touchStart",[(200,400)]); [T("touchMove",[(200,400-20*i)]) for i in range(1,9)]; T("touchEnd",[]); g.wait_for_timeout(500); t=g.evaluate(STATE); ok("one finger scrolls the page",t["scroll"]>60 and not t["near"],t["scroll"]); g.wait_for_function("()=>{const y=scrollY,same=window.lastY===y;window.lastY=y;return same}",polling=200); g.evaluate("scrollTo(0,0)")
                T("touchStart",[(180,300),(220,300)]); [T("touchMove",[(180-8*i,300),(220+8*i,300)]) for i in range(1,9)]; T("touchEnd",[]); g.wait_for_timeout(300); t=g.evaluate(STATE); ok("two fingers zoom",t["near"] and t["covers"] and t["scroll"]==0,(round(t["k"]/s["k"],2),t["near"],t["covers"],t["scroll"]))
                T("touchStart",[(200,300)]); [T("touchMove",[(200-6*i,300-10*i)]) for i in range(1,9)]; T("touchEnd",[]); g.wait_for_timeout(300); u=g.evaluate(STATE); ok("one finger moves the zoomed map",u["scroll"]==0 and u["x"]<t["x"]-20 and u["covers"],(round(u["x"]-t["x"]),round(u["y"]-t["y"]),u["covers"],u["scroll"]))
                g.screenshot(path="shots/front-390-zoomed.png")
            else:
                plus(g,1.49,True); t=g.evaluate(STATE); ok("plus works by touch, map takes the finger",t["near"] and g.evaluate("getComputedStyle(document.querySelector('.pano-view')).touchAction")=="none")
            for _ in range(4):
                if g.evaluate(STATE)["near"]: minus(g,True); g.wait_for_timeout(450)
            ok("minus by touch",settled(g,False)[0])
            g.locator(".pano-sign").last.tap(); g.wait_for_selector(".show"); ok("sign opens by touch","/hearts" in g.url,g.url)
        g.context.close()
    print("problems",sorted(set(bad))); sys.exit(bool(bad))
