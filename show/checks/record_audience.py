"""Records cheers and phrases with the real server, wide and on a phone: python record_audience.py ENGINE PORT
Three more viewers take part meanwhile. The server is the one that people visit."""
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright
eng,port=sys.argv[1:3]; U=f"http://127.0.0.1:{port}/reversi"; Path("shots").mkdir(exist_ok=True)
PICKS=(("好棋！","哇，好厲害！","心臟撲通撲通！"),("好緊張喔！","大家都好棒！","再來一場！"))
with sync_playwright() as p:
    b=getattr(p,eng).launch(); guests=[]
    def pick(g,text,tap): tap(g.get_by_role("button",name="說一句")); g.wait_for_timeout(700); tap(g.get_by_role("button",name=text)); g.wait_for_timeout(500); tap(g.get_by_role("button",name="說一句"))
    for n in range(3):
        g=b.new_context(viewport={"width":1280,"height":800}).new_page(); g.goto(U); g.wait_for_selector(".cheer"); g.locator(".cheer label").nth(n%2).click(); guests.append(g)
    for kind,size,touch in (("wide",(1280,800),False),("phone",(390,844),True)):
        size=dict(zip(("width","height"),size)); c=b.new_context(viewport=size,has_touch=touch,record_video_dir="shots/raw",record_video_size=size); g=c.new_page(); g.goto(U); g.wait_for_selector(".cheer"); tap=lambda l:l.tap() if touch else l.click()
        g.wait_for_timeout(2500); tap(g.locator(".cheer label").nth(1))
        for k in (0,0,0,1,1,2,2,0): tap(g.locator(".cheer button").nth(k)); g.wait_for_timeout(230)
        for n,o in enumerate(guests): pick(o,PICKS[touch][n],lambda l:l.click()); [o.locator(".cheer button").nth(i%3).click() for i in range(4+n)]
        pick(g,"這一手太漂亮了！",tap); g.wait_for_timeout(3000)
        for o in guests: [o.locator(".cheer button").nth(i%3).click() for i in range(6)]
        for k in (2,2,1,0,0,0): tap(g.locator(".cheer button").nth(k)); g.wait_for_timeout(260)
        g.wait_for_timeout(6000); video=g.video; c.close(); video.save_as(f"shots/audience-{kind}-{eng}.webm"); print(kind,"recorded",flush=True)
    b.close()
