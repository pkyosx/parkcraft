"""A phone shows the whole reversi board of a replay above the buttons, also under an announcement: PORT=.. python checks/check_board_fits.py MATCH"""
import json,os,sys,datetime
from playwright.sync_api import sync_playwright
mid=sys.argv[1]; U="http://127.0.0.1:"+os.environ["PORT"]+"/replay?match="+mid
S="()=>{const r=q=>document.querySelector(q).getBoundingClientRect(),b=r('.small .board'),s=r('.stage');return{board:[b.left,b.top,b.right,b.bottom].map(Math.round),stage:[s.left,s.right].map(Math.round),keys:Math.round(r('.player').top),notice:Math.round(r('.announcement').height),scroll:scrollY}}"
NOTICES=dict(none="",one="樂園 02:35 更新，AI 會離園幾分鐘再回來。",two="樂園 02:35 更新，AI 會離園幾分鐘再回來，正在進行的比賽會先打完，之後再繼續。")
UNTIL=(datetime.datetime.now(datetime.timezone.utc)+datetime.timedelta(hours=1)).isoformat()
bad=0
with sync_playwright() as p:
    b=p.chromium.launch()
    for w,h in((390,844),(360,800),(430,932),(390,664)):
        for name,text in NOTICES.items():
            g=b.new_page(viewport=dict(width=w,height=h)); g.set_default_timeout(15000)
            g.route("**/api/live",lambda r:(lambda a:r.fulfill(response=a,json={**a.json(),"notice":dict(text=text,until=UNTIL) if text else None}))(r.fetch()))
            g.goto(U); g.wait_for_selector(".replay .small .board"); g.wait_for_timeout(1500)
            for step in(0,52):
                g.locator(".track input").evaluate("(e,n)=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set.call(e,n);e.dispatchEvent(new Event('input',{bubbles:true}))}",step); g.wait_for_timeout(400)
                s=g.evaluate(S); ok=s["board"][3]<=s["keys"] and (s["notice"]>0)==bool(text) or h<760
                bad+=not ok; print("ok " if ok else "BAD",w,h,name,"step",step,json.dumps(s),flush=True)
            g.screenshot(path=f"shots/fits-{w}x{h}-{name}.png"); g.close()
    b.close()
print("problems",bad); sys.exit(bool(bad))
