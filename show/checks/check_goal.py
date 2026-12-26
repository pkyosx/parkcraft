"""How to win, under the picture: what matters early gives way after move 40, and nothing below moves. python check_goal.py ENGINE PORT (serve with START_STEP 34)"""
import re,sys,time
from playwright.sync_api import sync_playwright
eng,port=sys.argv[1:3]; bad=0
EARLY,LATE,HEARTS="怎麼贏：現在棋子多還不算贏，搶到角落、能下的地方多，才比較有利。","怎麼贏：夾住對手的棋子就能翻成自己的，最後棋子多的贏。","怎麼贏：紅心每張 1 分，黑桃 Q 13 分，分數最少的贏。26 分全收，反而算 0 分！"
with sync_playwright() as p:
    b=getattr(p,eng).launch()
    for w,h in ((1280,860),(390,844)):
        for motion in ("no-preference","reduce"):
            for game in ("reversi","hearts"):
                g=b.new_page(viewport={"width":w,"height":h},reduced_motion=motion); g.on("pageerror",lambda e:print("ERR",e)); g.goto(f"http://127.0.0.1:{port}/{game}"); g.wait_for_selector(".goal p")
                seen=set(); heights=set(); shot=set(); end=time.time()+(16 if game=="reversi" and motion!="reduce" else 2)
                while time.time()<end:
                    text,status,height=g.evaluate("()=>[document.querySelector('.goal p').textContent,document.querySelector('.status').textContent,document.querySelector('.goal p').offsetHeight]")
                    step=re.search(r"第 (\d+) 步",status); want=HEARTS if game=="hearts" else None if not step else EARLY if int(step[1])<=40 else LATE
                    if want and text!=want: bad+=1; print("BAD",w,motion,game,status,text)
                    seen.add(text); heights.add(height)
                    if text not in shot: shot.add(text); g.locator(".goal").scroll_into_view_if_needed(); g.screenshot(path=f"shots/goal-{game}-{w}-{motion}-{len(shot)}-{eng}.png")
                    g.wait_for_timeout(150)
                print(eng,w,motion,game,"texts",len(seen),"heights",sorted(heights))
                g.close()
print("problems",bad); sys.exit(bad>0)
