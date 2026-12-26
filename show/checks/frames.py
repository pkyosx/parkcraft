"""Pictures of one move of a match in the whole-match replay, frame by frame: frames.py MATCH STEP NAME MS,MS,... [phone]
A time may run past the end of the match."""
import os,sys
from playwright.sync_api import sync_playwright
mid,step,name=sys.argv[1],int(sys.argv[2]),sys.argv[3]; at=[int(x) for x in sys.argv[4].split(",")]; phone=sys.argv[5:]==["phone"]
with sync_playwright() as p:
    b=p.chromium.launch(); c=b.new_context(viewport=dict(width=390,height=844) if phone else dict(width=1280,height=800)); g=c.new_page()
    # The page's own clock is held, so each picture is exactly at its time.
    g.clock.install(); g.goto(f"http://127.0.0.1:{os.environ['PORT']}/replay?match={mid}"); 
    for _ in range(40):
        g.clock.run_for(100)
        if g.locator(".replay").count(): break
        g.wait_for_timeout(100)
    g.locator(".keys button",has_text="暫停").click(); g.clock.run_for(50); g.locator(".track input").fill(str(step-1)); g.clock.run_for(50); g.locator(".keys button",has_text="播放").first.click()
    # A pause shows the move completed, so the pictures come from playing on from the move before.
    while int(g.locator(".replay").get_attribute("data-step"))<step: g.clock.run_for(33)
    t0=int(g.locator(".replay").get_attribute("data-time"))
    now=0
    for ms in at:
        while now<ms: d=min(40,max(17,ms-now)); g.clock.run_for(d); now+=d
        g.locator(".stage").screenshot(path=f"shots/{name}-{ms:05d}.png"); print(name,ms,now,g.locator(".bubble").inner_text().replace("\n"," "))
