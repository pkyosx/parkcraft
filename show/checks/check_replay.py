"""A whole match from a shared link: python checks/check_replay.py MATCH NAME [chromium|webkit].
Plays it at 4 times the speed on two layouts, then tries every control, stills, incidents and a match that cannot be seen yet."""
import json,os,sys,time
from playwright.sync_api import sync_playwright
mid,name=sys.argv[1:3]; engine=(sys.argv[3:] or ["chromium"])[0]; H="http://127.0.0.1:"+os.environ["PORT"]; U=H+"/replay?match="
S="""()=>{const r=document.querySelector('.replay'),m=[...document.querySelectorAll('.track button')];return{t:+r.dataset.time,total:+r.dataset.total,step:+r.dataset.step,done:!!r.dataset.over,value:+r.querySelector('input').value,max:+r.querySelector('input').max,said:r.querySelector('input').ariaValueText??r.querySelector('input').getAttribute('aria-valuetext'),line:document.querySelector('.bubble:not(.quiet)')?.textContent??'',text:r.innerText,labels:m.map(b=>b.getAttribute('aria-label')),wide:document.documentElement.scrollWidth-innerWidth}}"""
bad=0
def want(ok,what):
    global bad; bad+=not ok; print("ok " if ok else "BAD",what,flush=True)
def faulty(route):
    r=route.fetch(); m=r.json(); e=m["events"]
    e[15].update(rejected=[dict(action=dict(x=9,y=1),reason="這一格不能下")],rejected_count=3); e[17].update(auto=True,fault="time"); e[19].update(fault="steps",fault_detail=dict(message="too many steps",line=12))
    route.fulfill(response=r,json=m)
with sync_playwright() as p:
    b=getattr(p,engine).launch(); film=engine=="chromium"; pages={}
    for k,w,h,extra in(("desktop",1280,900,{}),("phone",390,844,{}),("calm",390,844,dict(reduced_motion="reduce"))):
        size=dict(width=w,height=h); c=b.new_context(viewport=size,**extra,**(dict(record_video_dir="rec",record_video_size=size) if film and k!="calm" else {})); g=c.new_page(); g.set_default_timeout(15000)
        g.on("pageerror",lambda e:want(False,"page error "+str(e))); g.goto(U+mid); g.wait_for_selector(".replay"); pages[k]=g
    first=pages["desktop"].evaluate(S); want(first["step"]<=1 and not first["done"],"starts at the first step by itself"); want(all(x.startswith("跳到關鍵時刻") for x in first["labels"]),f"{len(first['labels'])} marks do not tell what they are about")
    pages["desktop"].wait_for_timeout(6000 if film else 1500)
    for k in("desktop","phone"): pages[k].get_by_role("button",name="4 倍").click()
    t=time.time(); rows={}; seen={"desktop":[],"phone":[]}; early=[]; shots=set()
    while time.time()-t<first["total"]/4000+15 and not all(r["done"] for r in rows.values() or [dict(done=False)]):
        for k in("desktop","phone"):
            r=rows[k]=pages[k].evaluate(S); seen[k].append(r["step"]); bad+=r["wide"]>0
            if not r["done"] and any(x in r["text"] for x in("獲勝","贏了","贏下","平手","並列第一","共 13 墩")): early.append((r["step"],r["line"]))
            if k not in shots and r["step"]>r["max"]*.6: shots.add(k); pages[k].screenshot(path=f"shots/{name}-{k}-middle.png")
        pages["desktop"].wait_for_timeout(120)
    for k in("desktop","phone"):
        r=rows[k]; want(r["done"] and r["said"]=="結果",f"{k} reaches the result, {r['total']/1000:.0f}s at normal speed"); want(seen[k]==sorted(seen[k]) and len(set(seen[k]))>r["max"]*.7,f"{k} went through {len(set(seen[k]))} of {r['max']} steps in order"); want(not any("關鍵時刻" in x for x in r["labels"]),k+" names every mark at the end")
        pages[k].wait_for_timeout(700); pages[k].screenshot(path=f"shots/{name}-{k}-end.png",full_page=True)
    g=pages["phone"]; where="""()=>{const box=(q)=>document.querySelector(q)?.getBoundingClientRect(),top=box('.stage').top,s=box('.stage > .story'),b=box('.stage .board'),c=box('.replay .player');return{board:b&&Math.round(b.top-top),story:!!s,free:!s||(s.bottom<=b.top+b.height*.03||s.top>=b.bottom)&&(s.bottom<=c.top||s.top>=c.bottom)}}"""
    end=g.evaluate(where); g.get_by_role("button",name="上一步").click(); g.wait_for_timeout(400); before=g.evaluate(where); g.get_by_role("button",name="下一步").click()
    want(end["free"] and abs(end["board"]-before["board"])<=2,f"on a phone the story of the match hides neither discs nor itself, and the board stays {before} {end}")
    want(not early,f"nothing about the winner before the end {early[:2]}"); print("   ",rows["desktop"]["line"])
    d=pages["desktop"]; key=lambda n:d.get_by_role("button",name=n,exact=True); at=lambda:(d.wait_for_timeout(350),d.evaluate(S))[1]; n=first["max"]
    key("上一步").click(); r=at(); want(r["step"]==n-1 and not r["done"],"back from the result to the last step")
    key("上一步").click(); r=at(); want(r["step"]==n-2,"one more step back"); d.wait_for_timeout(900); want(at()["step"]==n-2,"stays there")
    key("下一步").click(); key("下一步").click(); want(at()["done"],"forward to the result again"); want(key("下一步").is_disabled(),"no step after the result")
    key("上一步").click(); d.evaluate("()=>{const b=[...document.querySelectorAll('.keys button')].find(x=>x.textContent==='上一步');b.click();b.click();b.click()}"); want(at()["step"]==n-4,"three clicks at once all count"); s=d.locator(".track input"); s.focus(); d.keyboard.press("End"); at()
    key("重播").click(); r=at(); want(r["step"]<=2 and not r["done"],"starts again"); key("暫停").click(); x=at()["t"]; want(at()["t"]==x,"pause holds"); key("播放").click(); want(at()["t"]>x,"goes on")
    if first["labels"]:
        m=d.locator(".track button"); m.last.click(); r=at(); want(r["step"]>0 and not r["done"],f"a mark jumps close to it, step {r['step']}")
    s=d.locator(".track input"); s.focus(); d.keyboard.press("Home"); want(at()["step"]<=1,"Home goes to the start"); d.keyboard.press("End"); want(at()["done"],"End goes to the result")
    if pages["desktop"].evaluate(S)["max"]>8:
        s.focus(); d.keyboard.press("Home"); key("暫停").click() if key("暫停").count() else None; [key("下一步").click() for _ in range(6)]; s.focus(); back=[at()["step"]]
        while back[-1] and len(back)<12: d.keyboard.press("ArrowLeft"); back.append(at()["step"])
        want(back[-1]==0 and back==sorted(set(back),reverse=True),f"the arrow key goes back to the start {back}")
    c=pages["calm"]; r=c.evaluate(S); want(r["t"]==0 and r["step"]==0,"stills do not start by themselves"); c.get_by_role("button",name="下一步").click(); c.wait_for_timeout(500); want(1<=c.evaluate(S)["step"]<=4,"stills go step by step; four passes are one")
    c.get_by_role("button",name="播放",exact=True).click(); c.wait_for_timeout(4000); r=c.evaluate(S); want(r["step"]>=2,"stills play when asked"); c.screenshot(path=f"shots/{name}-calm.png",full_page=True)
    d.locator(".incidents summary").click(); want("這場沒有動作被退回" in d.locator(".incidents").inner_text() and d.locator(".message a").count()==1,"a clean match says so, and only authors see the data link"); d.route("**/api/matches/*",faulty); d.goto(U+mid); d.wait_for_selector(".incidents"); want(not d.locator(".incidents ol").is_visible(),"incidents are folded"); d.locator(".incidents summary").click(); q=d.locator(".incidents").inner_text()
    for x in("動作被退回 3 次","下在 （9, 1），這一格不能下","只保留前 1 次","超時，由章魚代打","超出運算上限","腳本第 12 行：too many steps"): want(x in q,"incident: "+x)
    d.screenshot(path=f"shots/{name}-incidents.png",full_page=True); d.locator(".incidents li button").nth(1).click(); want(at()["step"]==17,"an incident opens its step")
    want("/recap?match=" in d.locator(".message a").first.get_attribute("href"),"links to the recap"); d.goto(H+"/recap?match="+mid); d.wait_for_selector(".recap"); want("/replay?match=" in d.locator(".message a").first.get_attribute("href"),"and back")
    d.unroute("**/api/matches/*"); d.goto(U+"not-finished"); d.wait_for_selector(".message"); d.wait_for_timeout(600); want("播完後才看得到" in d.locator(".message").inner_text(),"an unfinished match tells nothing")
    v={k:str(pages[k].video.path()) for k in("desktop","phone")} if film else {}; [g.context.close() for g in pages.values()]; json.dump(v,open(f"rec/{name}.json","w")); b.close()
print("problems",bad); sys.exit(bool(bad))
