"""The chat window over the park, against the real server built with -tags trial: python check_float.py ENGINE PORT TRIAL_FILE [flat|three]
flat is the 2D map, three the 3D front page. Every person is a browser context of their own. Screenshots go to shots/."""
import json,re,sys
from pathlib import Path
from playwright.sync_api import sync_playwright
eng,port,trial,part=sys.argv[1],sys.argv[2],Path(sys.argv[3]),sys.argv[4]; U=f"http://127.0.0.1:{port}"; HOME="/?island=gate" if part=="flat" else "/"; NASTY="<img src=x onerror=alert(1)> <b>嗨</b> https://example.com"; step=lambda *a:print("ok",*a,flush=True); Path("shots").mkdir(exist_ok=True); tag=eng[:2]+part[:1]
with sync_playwright() as p:
    b=getattr(p,eng).launch(**({"args":["--use-angle=metal","--enable-gpu","--ignore-gpu-blocklist"]} if eng=="chromium" and part=="three" else {})); errors=[]
    def person(path=HOME,w=1280,h=800):
        g=b.new_context(viewport={"width":w,"height":h},has_touch=w<700,reduced_motion="reduce").new_page(); g.set_default_timeout(20000); g.on("pageerror",lambda e:errors.append(str(e))); g.on("dialog",lambda d:errors.append("dialog")); g.goto(U+path); return g
    shot=lambda g,n:g.screenshot(path=f"shots/float-{part}-{n}-{eng}.png")
    button=lambda g:g.get_by_role("button",name=re.compile("^聊天"))
    window=lambda g:g.locator("#chat-window")
    room=lambda g:g.frame_locator('#chat-window iframe')
    def join(g,name): f=room(g); f.get_by_label("取個名字").fill(name); f.get_by_role("button",name="加入").click(); f.locator(".row").wait_for(); g.wait_for_timeout(3500) # joining counts as something said
    def say(g,text): f=room(g); box=f.get_by_label("訊息",exact=True); box.fill(text); box.press("Enter"); f.locator(".chat li:not([data-state])",has_text=text).wait_for()
    def newest(g): last,log=(room(g).locator(x).last.bounding_box() for x in (".chat ol > li",".chat ol")); assert last["y"]+last["height"]<=log["y"]+log["height"]+1 and last["y"]>=log["y"]-1 and log["y"]+log["height"]<=room(g).get_by_label("訊息",exact=True).bounding_box()["y"],(last,log)
    try:
        a=person(); button(a).wait_for(); a.wait_for_function("[...document.querySelectorAll('button')].some(e=>e.ariaLabel==='聊天，聊天室裡現在 0 人')"); assert window(a).count()==0; button(a).click(); room(a).locator(".join").wait_for(); a.wait_for_timeout(600); box=window(a).bounding_box(); assert box["x"]>640 and box["y"]>200 and box["x"]+box["width"]<=1280-60 and box["y"]+box["height"]<=800,box; shot(a,"wide-door"); step("the window floats in the lower right corner")
        join(a,tag+"小明"); say(a,"大家好 "+NASTY); assert room(a).locator(".chat li :is(a,img,b b,span b)").count()==0 and room(a).locator(".row li",has_text=tag+"小明").is_visible() and room(a).locator("html").evaluate("e=>e.scrollWidth<=e.clientWidth"); shot(a,"wide-inside"); step("names are in sight, and words stay plain text")
        m=person(w=390,h=844); button(m).tap(); room(m).locator(".join").wait_for(); m.wait_for_timeout(600); box=window(m).bounding_box(); assert box["x"]==0 and box["width"]==390 and 380<box["y"]<450 and abs(box["y"]+box["height"]-844)<1,box; assert tag+"小明" not in room(m).locator("body").inner_text() and "大家好" not in room(m).locator("body").inner_text(); shot(m,"phone-door"); join(m,tag+"小華"); say(m,"我用手機"); shot(m,"phone-inside"); step("on a phone it comes from below, and the park is still there")
        frame=room(a).locator("html").element_handle(); room(a).get_by_label("訊息",exact=True).fill("打到一半"); a.get_by_role("button",name="縮小聊天室").click(); assert not window(a).is_visible(); m.wait_for_timeout(3500); say(m,"第一句"); m.wait_for_timeout(3500); say(m,"第二句")
        a.wait_for_function("[...document.querySelectorAll('button')].some(e=>/^聊天.*，2 則新訊息$/.test(e.ariaLabel??''))",timeout=30000); shot(a,"wide-small"); step("small, the button counts what is new")
        if part=="flat": a.get_by_role("button",name="島嶼").click(); a.locator(".islands li button").nth(2).click()
        else: a.evaluate("park.flyTo?.({island:'reversi'})")
        a.wait_for_timeout(1500); button(a).click(); assert room(a).get_by_label("訊息",exact=True).input_value()=="打到一半" and frame.evaluate("e=>e.isConnected"); a.wait_for_function("[...document.querySelectorAll('button')].every(e=>!/則新訊息/.test(e.ariaLabel??''))"); step("another island leaves the window and what is being typed as they are")
        a.goto(U+("/" if part=="flat" else "/?island=gate")); room(a).get_by_label("訊息",exact=True).wait_for(); assert room(a).get_by_label("訊息",exact=True).input_value()=="打到一半"; a.goto(U+HOME); room(a).get_by_label("訊息",exact=True).wait_for(); a.get_by_role("button",name="關掉聊天室").click(); assert window(a).count()==0; a.reload(); button(a).wait_for(); a.wait_for_timeout(1000); assert window(a).count()==0; step("it is back after a change between 2D and 3D, and gone once it was closed")
        line=room(m).locator(".chat li",has_text="大家好"); line.locator("p").tap(); line.get_by_role("button",name="檢舉").click(); line.get_by_role("button",name="確定檢舉").click(); room(m).get_by_text("已檢舉").wait_for(); step("a line can be reported in the window")
        trial.write_text(json.dumps({"dead":True})); m.wait_for_timeout(3500); field=room(m).get_by_label("訊息",exact=True); field.fill("沒人檢查的話"); field.press("Enter"); room(m).locator(".chat li[data-state]",has_text="沒人檢查的話").or_(room(m).locator(".chat > .chat-note").first).first.wait_for(); m.wait_for_timeout(4000); c=person(w=1100,h=700); button(c).click(); trial.write_text("{}"); join(c,tag+"小強"); room(c).locator(".chat li",has_text="我用手機").wait_for(); assert room(c).locator(".chat li",has_text="沒人檢查的話").count()==0; shot(m,"phone-no-checker"); step("without a checker nobody else gets to see what is said")
        for w,h in ((390,844),(360,640)):
            k=m if w==390 else person(w=w,h=h)
            if k is not m: button(k).tap(); join(k,tag+"小美"); shot(k,"phone-360")
            field=room(k).get_by_label("訊息",exact=True); field.focus()
            # What Safari does: the page stays as it is, and only what one sees of it gets smaller.
            k.evaluate("under=>{Object.defineProperty(visualViewport,'height',{configurable:true,get:()=>innerHeight-under});visualViewport.dispatchEvent(new Event('resize'))}",300); k.wait_for_timeout(400); at=field.bounding_box(); top=window(k).bounding_box(); assert top["y"]>=0 and at["y"]>=top["y"] and at["y"]+at["height"]<=h-300,(w,h,at,top); shot(k,f"keys-{w}")
            newest(k)
        step("the field and the last line stay above the keyboard")
        old=person("/chat",390,844); room(old).locator(".join").wait_for(); assert "chat" not in old.url; step("an old link opens the park with the window")
        for n in range(6): g=person("/chat?here",300,400); g.get_by_label("取個名字").fill(f"{tag}路人甲乙{n}"); g.get_by_role("button",name="加入").click(); g.locator(".people").wait_for()
        more=room(m).get_by_role("button",name=re.compile("還有 .* 人")); more.wait_for(); shot(m,"phone-many"); assert room(m).locator(".row ul").bounding_box()["height"]<40; more.click(); room(m).locator(".row li:visible",has_text="路人甲乙5").wait_for(); m.wait_for_timeout(300); newest(m); shot(m,"phone-all"); step("one row of names, and the others behind a button")
        trial.write_text(json.dumps({"no_chat":True})); room(m).get_by_text("聊天室目前關閉").wait_for(); assert room(m).locator(".chat li,.row,.chat form").count()==0; button(a).wait_for(state="hidden",timeout=90000); trial.write_text("{}"); step("closed, it says so, and the button is gone")
    except Exception:
        for n,x in enumerate(b.contexts): shot(x.pages[0],f"failed-{n}")
        raise
    assert not errors,errors; b.close()
print("PASS",eng,part)
