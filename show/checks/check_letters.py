"""Letters to those who run the park, against the real server built with -tags trial: python check_letters.py ENGINE PORT CONSOLE_PORT TRIAL_FILE PASSWORD
Every viewer is a browser context of its own. Screenshots go to shots/."""
import json,sys
from pathlib import Path
from playwright.sync_api import sync_playwright
eng,port,desk,trial,password=sys.argv[1],sys.argv[2],sys.argv[3],Path(sys.argv[4]),sys.argv[5]; U=f"http://127.0.0.1:{port}"; A=f"http://127.0.0.1:{desk}/admin/"
NASTY='<img src=x onerror=alert(1)> https://example.com'; step=lambda *a:print("ok",*a,flush=True)
def park(**k): trial.write_text(json.dumps(k))
park(); Path("shots").mkdir(exist_ok=True)
with sync_playwright() as p:
    b=getattr(p,eng).launch(); errors=[]
    def page(path,w=1280,h=900,**k):
        g=b.new_context(viewport={"width":w,"height":h},**k).new_page(); g.set_default_timeout(15000); g.on("pageerror",lambda e:errors.append(str(e))); g.on("dialog",lambda d:errors.append("dialog")); g.goto(U+path); return g
    shot=lambda g,name:g.screenshot(path=f"shots/letters-{name}-{eng}.png",full_page=True)
    fits=lambda g:g.evaluate("document.documentElement.scrollWidth<=innerWidth")
    said=lambda g,id,text:g.wait_for_function("([id,t])=>document.getElementById(id).textContent.includes(t)",arg=[id,text])
    def send(g,text):
        g.locator("#text").fill(text); g.get_by_role("button",name="送出",exact=True).click(); said(g,"message","已送出"); return g.locator("#secret").inner_text()
    a,m,x=page("/letter"),page("/letter",390,844,has_touch=True),page("/letter")
    for g in (a,m,x): g.locator("#write").wait_for()
    a.locator("#text").fill("長"*501); assert "501／500" in a.locator("#count").inner_text(); a.get_by_role("button",name="送出",exact=True).click(); said(a,"message","最多 500 個字"); assert len(a.locator("#text").input_value())==501; step("too long is told, and the draft stays")
    code=send(a,"第一行\n"+NASTY); assert len(code)==19 and a.locator("#letters article").count()==1 and a.locator("#letters a,#letters img").count()==0; assert "1925" in a.locator("#help").inner_text(); shot(a,"wide-sent"); step("sent, with a code, as plain text")
    phone=send(m,"手機寫的申訴"); assert fits(m); shot(m,"phone-sent"); step("sent at 390 px without sideways scrolling")
    m.set_viewport_size({"width":390,"height":500}); m.locator("#text").focus(); m.wait_for_timeout(300); box=m.locator("#text").bounding_box(); assert box["y"]>=0 and box["y"]+box["height"]<=500,box; m.set_viewport_size({"width":390,"height":844}); step("the field fits above a simulated keyboard")
    def find(g,code): g.locator("#typed").fill(code); g.get_by_role("button",name="查看").click()
    find(x,code.lower().replace("-"," ")); x.locator("#found article").wait_for(); assert "第一行" in x.locator("#found").inner_text() and x.locator("#found a,#found img").count()==0 and code not in x.url; step("the code opens it in another browser")
    # the console
    def login(name="Alice",w=1280,h=900):
        g=b.new_context(viewport={"width":w,"height":h}).new_page(); g.set_default_timeout(15000); g.on("pageerror",lambda e:errors.append(str(e))); g.goto(A); g.locator("#who").select_option(name); g.locator("#password").fill(password); g.get_by_role("button",name="登入",exact=True).click(); g.locator("#views button").first.wait_for(); return g
    c=login(); c.evaluate("show('overview')"); gauge=c.locator(".gauge",has_text="給管理員的話"); gauge.wait_for(); assert "2" in gauge.locator("strong").inner_text() and "第一行" not in c.locator("body").inner_text(); shot(c,"console-overview"); gauge.click()
    c.get_by_role("heading",name="給管理員的話").wait_for(); assert "還沒處理 2 則" in c.locator("#list").inner_text(); shot(c,"console-list")
    c.get_by_role("button",name="第一行").click(); c.locator("blockquote.letter").first.wait_for(); assert c.locator("#list a,#list img").count()==0; c.locator("#list textarea").fill("謝謝，"+NASTY); c.get_by_role("button",name="送出回覆").click(); said(c,"message","已回覆"); shot(c,"console-letter")
    c.get_by_role("button",name="標成處理完").click(); c.locator("#confirmYes").click(); said(c,"message","已標成處理完"); step("read, answered and done at the console")
    c.set_viewport_size({"width":390,"height":844}); c.wait_for_timeout(200); assert fits(c),"console at 390 px"; shot(c,"console-phone"); step("the console fits 390 px")
    a.reload(); a.locator(".reply").wait_for(); assert "謝謝" in a.locator("#letters").inner_text() and "已處理完" in a.locator("#letters").inner_text() and "Alice" not in a.locator("body").inner_text() and a.locator("#letters a,#letters img").count()==0; shot(a,"wide-reply"); step("the author sees the reply, not who wrote it")
    # limits
    send(a,"第二則"); send(a,"第三則"); a.locator("#text").fill("第四則"); a.get_by_role("button",name="送出",exact=True).click(); said(a,"message","以後可以再送"); assert a.locator("#text").input_value()=="第四則"; step("limit:",a.locator("#message").inner_text())
    for n in range(10): find(x,"AAAA-AAAA-AAAA-AAA"+"23456789AB"[n]); said(x,"missing","找不到"); x.evaluate("document.getElementById('missing').textContent=''")
    find(x,code); said(x,"missing","輸錯太多次"); shot(x,"codes"); step("guessing stops:",x.locator("#missing").inner_text())
    # deleting: twice to be sure
    one=a.locator("#letters article",has_text="第三則"); one.get_by_role("button",name="刪除這則").click(); one.get_by_role("button",name="確定刪除").click(); a.wait_for_function("!document.getElementById('letters').textContent.includes('第三則')"); assert a.locator("#letters article").count()==2; step("one letter deleted")
    v=page("/privacy"); v.locator("span.letters a").wait_for(); assert v.locator(".no-letters").is_hidden() and "Claude" in v.locator("body").inner_text(); shot(v,"privacy")
    h=page("/?island=gate"); menu=lambda:h.get_by_role("button",name="選單",exact=True).click(timeout=90000); menu(); h.locator('#menu a[href="/letter"]').wait_for(timeout=90000); w=page("/reversi"); w.locator('footer a[href="/letter"]').wait_for(timeout=90000); step("the way in: privacy, front page and show")
    # jail: everything else is shut, this is not
    park(jail=["all"]); w.locator('.cheer button[aria-label^="送愛心"]').first.wait_for(timeout=90000); w.locator('.cheer button[aria-label^="送愛心"]:enabled').first.click(timeout=90000); w.get_by_role("link",name="有話想對管理員說").first.wait_for(timeout=30000); shot(w,"jail"); w.get_by_role("link",name="有話想對管理員說").first.click(); w.locator("#write").wait_for(); send(w,"我想申訴"); step("from jail to a letter"); park()
    a.goto(U+"/privacy"); a.get_by_role("button",name="刪除這個瀏覽器的紀錄").click(); said(a,"message","寫給管理員的話"); a.goto(U+"/letter"); a.get_by_text("這個瀏覽器沒有送出過").wait_for(); step("deleting this browser deletes its letters")
    # a name of somebody who cleared the browser is taken away at the console
    k=page("/reversi"); k.locator('.cheer button[aria-label^="送"]:enabled,.guess button[aria-pressed]').first.click(timeout=90000); k.locator(".name-card input").fill("海葵"); k.get_by_role("button",name="就用這個名字").click(); k.locator(".name-card").wait_for(state="detached"); k.goto(U+"/grid"); k.get_by_text("你好，海葵").wait_for()
    c.set_viewport_size({"width":1280,"height":900}); c.evaluate("show('letters')"); tool=c.locator("section.part",has_text="依名字刪除"); tool.locator("input").fill("海葵"); tool.get_by_role("button",name="找找看").click(); tool.get_by_text("現在用這個名字").wait_for(); assert "海葵" not in c.evaluate("decodeURIComponent(location.href)"); shot(c,"console-name")
    tool.get_by_role("button",name="刪除",exact=True).click(); c.locator("#confirmYes").click(); said(c,"message","已刪除"); k.reload(); k.get_by_role("button",name="取個名字").click(); k.get_by_text("你的名字已移除，請重新取一個").wait_for(); shot(k,"name-removed"); step("a name is taken away at the console, and its owner is told")
    # closed: no way in, but replies stay
    c.evaluate("api('switches/letters/close',{})"); m.reload(); m.locator("#closed").wait_for(); assert m.locator("#write").is_hidden() and "手機寫的申訴" in m.locator("#letters").inner_text(); shot(m,"closed")
    v.reload(); v.locator(".no-letters").wait_for(); v.wait_for_timeout(500); assert v.locator("span.letters").is_hidden(); h.reload(); menu(); h.locator('#menu a[href="/privacy"]').wait_for(timeout=90000); h.locator('a[href="/letter"]').wait_for(state="detached"); c.evaluate("api('switches/letters/open',{})"); step("closed: no way in, letters sent before can be read")
    assert not errors,errors; b.close()
print("PASS",eng)
