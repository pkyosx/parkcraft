"""Small window: swapping, staying in step, corners, keyboard, back button, nothing covered."""
import sys,glob,json,time
from playwright.sync_api import sync_playwright
eng,port,touch=sys.argv[1],sys.argv[2],len(sys.argv)>3; U=f"http://127.0.0.1:{port}"; w,h=(390,844) if touch else (1280,860)
G={n:json.load(open(f"games/{n}.json"))["events"] for n in("r16-140","hearts-close")}
with sync_playwright() as p:
    b=getattr(p,eng).launch(); bad=[]
    c=b.new_context(viewport={"width":w,"height":h},has_touch=touch,device_scale_factor=2 if touch else 1); g=c.new_page(); g.set_default_timeout(5000); g.on("pageerror",lambda e:bad.append(str(e))); ref=c.new_page()
    main=lambda:g.locator("h1").inner_text(); mini=lambda:g.locator(".mini").get_attribute("aria-label") if g.locator(".mini").count() else None; nap=lambda n=250:g.wait_for_timeout(n)
    path=lambda:g.evaluate("location.pathname+location.search"); step=lambda q:int(q.get_attribute("data-step"))
    def tidy(when):
        o=g.evaluate("document.documentElement.scrollWidth-innerWidth")
        if o: bad.append(f"overflow {o} {when}")
        r=g.evaluate("""()=>{const m=document.querySelector('.mini');if(!m)return [];const a=m.getBoundingClientRect(),hit=[];for(const s of ['.stage svg[role=img][aria-label$=棋盤] rect','.stage svg.board','.bar button','.stage .plate','.stage .status','header a']){for(const e of document.querySelectorAll(s)){const x=e.getBoundingClientRect();if(x.width&&a.left<x.right-1&&a.right>x.left+1&&a.top<x.bottom-1&&a.bottom>x.top+1){hit.push(s);break}}}return hit}""")
        return r
    g.goto(U+"/reversi?table=1"); g.wait_for_selector(".stage"); g.evaluate("window.kept=1"); nap(600); assert main()=="黑白棋" and mini() is None and tidy("start")==[]
    g.locator(".others a",has_text="傷心小棧").click(); nap(); assert (main(),mini(),path())==("傷心小棧","小視窗：黑白棋","/hearts?table=2"),(main(),mini(),path()); print("left a match: small window appears; focus on",g.evaluate("document.activeElement.tagName"))
    nap(900); ref.goto(U+"/reversi?table=1"); ref.wait_for_selector(".stage"); ref.wait_for_timeout(500); gaps=[]
    for _ in range(12): gaps.append(abs(step(g.locator(".mini"))-step(ref.locator(".move")))); nap(300)
    print("small window against a fresh full page, step gaps",gaps); assert max(gaps)<=1
    # numbers in the small window follow the record
    wrong=0; seen=0; t=time.time()
    while time.time()-t<9:
        s=g.evaluate("()=>{const m=document.querySelector('.mini');return [+m.dataset.step,[...m.querySelectorAll('ul:not(.said) b')].map(x=>+x.textContent)]}"); e=G["r16-140"]
        if s[0]>=1: seen+=1; wrong+=s[1] not in (e[s[0]]["position"]["scores"],e[s[0]-1]["position"]["scores"])
        nap(60)
    print("small window numbers checked",seen,"wrong",wrong); assert not wrong
    g.screenshot(path=f"shots/pip-hearts-{eng}-{w}.png")
    g.locator(".mini-open").click(); nap(); assert (main(),mini(),path())==("黑白棋","小視窗：傷心小棧","/reversi?table=1"); print("swapped; main step",step(g.locator(".move")),"fresh page",step(ref.locator(".move"))); assert abs(step(g.locator(".move"))-step(ref.locator(".move")))<=1
    g.screenshot(path=f"shots/pip-reversi-{eng}-{w}.png")
    if touch: g.locator(".mini-open").click(); nap(500); print("hearts big, small window covers",tidy("hearts")); g.screenshot(path=f"shots/pip-hearts2-{eng}-{w}.png"); g.locator(".mini-open").click(); nap(400)
    # corners
    for spot in ("bottom-right","bottom-left","top-left","top-right"):
        q=g.locator(".mini").bounding_box(); x,y=q["x"]+q["width"]*.35,q["y"]+q["height"]*.55; X=60 if "left" in spot else w-60; Y=120 if "top" in spot else h-60
        if touch and eng=="chromium":
            s=c.new_cdp_session(g); s.send("Input.dispatchTouchEvent",{"type":"touchStart","touchPoints":[{"x":x,"y":y}]})
            for k in range(1,9): s.send("Input.dispatchTouchEvent",{"type":"touchMove","touchPoints":[{"x":x+(X-x)*k/8,"y":y+(Y-y)*k/8}]})
            s.send("Input.dispatchTouchEvent",{"type":"touchEnd","touchPoints":[]})
        else: g.mouse.move(x,y); g.mouse.down(); g.mouse.move((x+X)/2,(y+Y)/2,steps=4); g.mouse.move(X,Y,steps=4); g.mouse.up()
        nap(); assert g.locator(".mini").get_attribute("data-corner")==spot,(spot,g.locator(".mini").get_attribute("data-corner")); assert main()=="黑白棋","a drag opened the match"; print(spot,"covers",tidy(spot)); g.screenshot(path=f"shots/pip-{spot}-{eng}-{w}.png")
    # keyboard
    g.locator(".mini-move").focus(); g.keyboard.press("ArrowDown"); nap(100); assert g.locator(".mini").get_attribute("data-corner")=="bottom-right"; g.keyboard.press("ArrowLeft"); nap(100); assert g.locator(".mini").get_attribute("data-corner")=="bottom-left"; g.keyboard.press("ArrowRight"); g.locator(".mini-open").focus(); g.keyboard.press("Enter"); nap(); assert main()=="傷心小棧"
    # lobby and browser back; a third match replaces the small one
    g.locator("header a").first.click(); nap(); assert (main(),mini())==("八爪樂園","小視窗：傷心小棧"); assert tidy("lobby") is not None; g.screenshot(path=f"shots/pip-lobby-{eng}-{w}.png")
    g.locator(".lobby a").nth(2).click(); nap(); assert main()=="黑白棋" and mini()=="小視窗：傷心小棧" and path()=="/reversi?table=3"; g.locator(".others a").first.click(); nap(); assert path()=="/reversi?table=1" and mini()=="小視窗：黑白棋" and g.locator(".mini").count()==1
    g.go_back(); nap(); assert path()=="/reversi?table=3" and mini()=="小視窗：黑白棋"; g.go_back(); nap(); assert main()=="八爪樂園" and mini()=="小視窗：黑白棋"
    g.locator(".mini-close").click(); nap(); assert mini() is None; assert g.evaluate("window.kept")==1; print("never reloaded")
    r=b.new_context(viewport={"width":w,"height":h},reduced_motion="reduce").new_page(); r.goto(U+"/hearts"); r.wait_for_selector(".stage"); r.locator("header a").first.click(); r.wait_for_selector(".mini"); print("reduced motion: small window step",step(r.locator(".mini")))
    print(eng,w,"ok, problems",bad); assert not bad
