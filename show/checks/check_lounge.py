"""The room for all people, against the real server built with -tags trial: python check_lounge.py ENGINE PORT TRIAL_FILE [talk|fits]
Every person is a browser context of their own. Screenshots go to shots/."""
import json,re,sys
from pathlib import Path
from playwright.sync_api import sync_playwright
eng,port,trial=sys.argv[1],sys.argv[2],Path(sys.argv[3]); part=(sys.argv[4:]+["all"])[0]; NASTY="<img src=x onerror=alert(1)> <b>嗨</b> https://example.com"; U=f"http://127.0.0.1:{port}"; step=lambda *a:print("ok",*a,flush=True); Path("shots").mkdir(exist_ok=True)
WARN="不要相信陌生人，也不要說出自己或別人的個人資料。"
with sync_playwright() as p:
    b=getattr(p,eng).launch(); errors=[]; tag=eng[:2]
    def person(path,w=1280,h=900):
        g=b.new_context(viewport={"width":w,"height":h},has_touch=w<700).new_page(); g.set_default_timeout(15000); g.on("pageerror",lambda e:errors.append(str(e))); g.on("dialog",lambda d:errors.append("dialog")); g.goto(U+path); return g
    shot=lambda g,n:g.screenshot(path=f"shots/lounge-{n}-{eng}.png")
    fits=lambda f:f.locator("html").evaluate("e=>e.scrollWidth<=e.clientWidth+1")
    def join(f,name): f.get_by_label("取個名字").fill(name); f.get_by_role("button",name="加入").click(); f.locator(".people,.row").wait_for(); f.locator("html").page.wait_for_timeout(3500) # joining counts as something said
    def say(f,text): box=f.get_by_label("訊息",exact=True); box.fill(text); box.press("Enter"); f.locator(".chat li",has_text=text).wait_for()
    try:
        if part!="fits":
            a=person("/?island=gate"); a.get_by_role("button",name=re.compile("^聊天")).click(); f=a.frame_locator('iframe[title="聊天室"]')
            f.get_by_text("擋不住有人用 AI 開瀏覽器假裝成人類").wait_for(); door=f.locator(".join").inner_text(); assert "其他人會看到你的名字" in door and "名字和留言說了就公開。留言保留 7 天。" in door and "樂園不會把留言傳給島上的 AI，但這裡是公開的，請不要說出個人資料" in door and f.locator(".people,.row,.chat li[data-state]").count()==0; shot(a,"wide-door"); step("a button on the island opens the door, with what others will see")
            join(f,tag+"小明"); say(f,"大家好 "+NASTY); f.locator(".chat li:not([data-state])",has_text=NASTY).wait_for(); assert f.get_by_text(WARN).is_visible() and f.locator(".chat li :is(a,img,b b,span b)").count()==0 and fits(f); shot(a,"wide-inside"); step("joined and talks, as plain text")
            c=person("/chat?here",390,844); c.locator(".join").wait_for(); assert "大家好" not in c.locator("body").inner_text() and tag+"小明" not in c.locator("body").inner_text() and fits(c); shot(c,"phone-door"); step("who has not joined sees neither words nor names")
            c.get_by_label("取個名字").fill(tag+"小明"); c.get_by_role("button",name="加入").click(); c.get_by_text("這個名字不能用").wait_for(); c.wait_for_timeout(3500); join(c,tag+"小華"); c.locator(".chat li",has_text=NASTY).wait_for(); assert c.locator(".chat li :is(a,img,b b,span b)").count()==0; step("a taken name does not get in, another does")
            c.locator(".people li").first.wait_for(); people=c.locator(".people li").all_inner_texts(); assert len(people)>=2 and all("#" in one for one in people) and sum("你" in one for one in people)==1,people; shot(c,"phone-people"); step("both are listed with a number, without a tap",people)
            c.wait_for_timeout(3500); say(c,"壞話"); f.locator(".chat li",has_text="壞話").wait_for(); c.wait_for_timeout(3500); say(c,"我用手機"); f.locator(".chat li",has_text="我用手機").wait_for(); assert f.locator(":is(.people,.row) li").count()>=2; shot(c,"phone-inside"); step("they hear each other")
            f.get_by_role("button",name="改名").click(); f.get_by_label("取個名字").fill(tag+"小華"); f.get_by_role("button",name="改名").click(); f.get_by_text("這個名字不能用").wait_for(); shot(a,"wide-rename"); a.wait_for_timeout(3500); f.get_by_label("取個名字").fill(tag+"小明二號"); f.locator(".join button[type=submit]").click(); f.locator(":is(.people,.row) li",has_text=tag+"小明二號").wait_for(state="attached"); c.locator(".people summary",has_text="在線").wait_for(); assert f.locator(".chat-as b").inner_text()==tag+"小明二號" and f.locator(".chat li",has_text="大家好").locator("b").inner_text().startswith(tag+"小明#"); step("another name, while the old words keep the old one")
            line=c.locator(".chat li",has_text="大家好"); line.locator("p").tap(); line.get_by_role("button",name="檢舉").click(); line.get_by_role("button",name="確定檢舉").click(); c.get_by_text("已檢舉").wait_for(); assert c.locator(".chat li",has_text="大家好").count()==0; step("reported words are gone for the one who reports")
            c.reload(); c.locator(".people").wait_for(); assert c.locator(".join").count()==0; step("who has joined need not do it again")
            trial.write_text(json.dumps({"no_chat":True}))
            for g in (f,c): g.get_by_text("聊天室目前關閉").wait_for(); assert g.locator(".chat li,.people,.row,.chat form").count()==0 and fits(g)
            shot(c,"phone-closed"); shot(a,"wide-closed"); trial.write_text("{}")
            for g in (f,c): g.get_by_label("訊息",exact=True).wait_for(); g.locator(".chat li",has_text="我用手機").wait_for()
            step("closing says why, and opening it again needs no second joining")
            c.goto(U+"/privacy"); c.get_by_role("button",name="刪除這個瀏覽器的紀錄").click(); c.wait_for_timeout(2500); f.locator(".chat li",has_text="我用手機").wait_for(state="detached"); c.goto(U+"/chat?here"); c.locator(".join").wait_for(); step("deleting takes the words and the person away")
        if part!="talk":
            small=person("/chat?here",360,640); join(small,tag+"小美"); say(small,"大家好 "+NASTY); box=small.get_by_label("訊息",exact=True).bounding_box(); assert fits(small) and box["y"]+box["height"]<=640 and small.locator(".chat ol").bounding_box()["height"]>=150; shot(small,"small-inside"); small.context.close(); step("360 x 640 has room for the talk and the field")
            for w,h in ((390,844),(360,640)):
                row=person("/?island=hearts",w,h); row.get_by_role("button",name=re.compile("^聊天")).wait_for(); tops=row.evaluate("[...document.querySelectorAll('.world > header :is(nav, .islands) > button')].map(e=>e.getBoundingClientRect()).filter(r=>r.width&&r.top<100).map(r=>r.top)"); shot(row,f"row-{w}"); assert len(tops)==5 and len(set(tops))==1,(w,tops); row.context.close()
            step("five buttons in one row, with the longest name of an island")
            for w,h in ((390,844),(360,640)):
                m=person("/?island=gate",w,h); button=m.get_by_role("button",name=re.compile("^聊天")); button.wait_for(); m.wait_for_timeout(1500); box=button.bounding_box(); assert box["x"]>=0 and box["x"]+box["width"]<=w,(w,box); assert m.evaluate("document.documentElement.scrollWidth<=innerWidth"); shot(m,f"island-{w}"); button.tap(); m.frame_locator('iframe[title="聊天室"]').locator(".join").wait_for(); shot(m,f"window-{w}"); m.context.close()
            step("the button and the window fit a phone")
            c=person("/chat?here",390,844); join(c,tag+"小安")
            c.set_viewport_size({"width":390,"height":480}); c.get_by_label("訊息",exact=True).focus(); c.wait_for_timeout(400); box=c.get_by_label("訊息",exact=True).bounding_box(); assert box["y"]>=0 and box["y"]+box["height"]<=480 and fits(c); shot(c,"phone-low"); c.set_viewport_size({"width":390,"height":844}); step("the field stays in sight when little height is left")
    except Exception:
        for n,x in enumerate(b.contexts): shot(x.pages[0],f"failed-{part}-{n}")
        raise
    assert not errors,errors; b.close()
print("PASS",eng,part)
