"""Films the end of one match, the introduction and the start of the next: python record_intro.py PATH NAME [guess]
Serve it with NOTICE=24 and a late start step. Without guess the page is as it is while guessing is closed."""
import os,subprocess,sys,tempfile,time
from playwright.sync_api import sync_playwright
path,name=sys.argv[1:3]; guess=sys.argv[3:]==["guess"]; U="http://127.0.0.1:"+os.environ["PORT"]+"/"+path
S="()=>({intro:!!document.querySelector('.prologue'),step:+(document.querySelector('.move')?.dataset.step??-1)})"
with sync_playwright() as p, tempfile.TemporaryDirectory() as rec:
    b=p.chromium.launch(); pages={}
    # Tall enough for the panels below the stage.
    for k,w,h,scale in(("桌面",1280,1180,1),("手機寬度",390,1180,2)):
        c=b.new_context(viewport=dict(width=w,height=h),extra_http_headers={"X-Test-Viewer":k},record_video_dir=rec,record_video_size=dict(width=w,height=h)); g=c.new_page()
        if not guess: g.route("**/api/guess/**",lambda r:r.fulfill(status=404,json={}))
        t=time.time(); g.goto(U); g.wait_for_selector(".status"); pages[k]=(g,time.time()-t,scale)
    d=pages["桌面"][0]; end=time.time()+80; seen=chosen=False
    while time.time()<end:
        s=d.evaluate(S); seen=seen or s["intro"]
        if guess and seen and not chosen and all(g.locator(".guess button").count() for g,*_ in pages.values()): chosen=True; d.wait_for_timeout(2500); [g.locator(".guess button").first.click() for g,*_ in pages.values()]
        if seen and not s["intro"] and s["step"]>=2: break
        d.wait_for_timeout(100)
    else: sys.exit("the next match did not start")
    d.wait_for_timeout(3000); print("story:",pages["手機寬度"][0].locator("main").inner_text()[-300:].replace("\n"," | "))
    for k,(g,lead,scale) in pages.items():
        v=g.video.path(); g.context.close(); subprocess.run(["nice","-n","19","ffmpeg","-v","error","-y","-ss",f"{lead:.2f}","-i",str(v),"-vf",f"scale=iw*{scale}:-2:flags=lanczos","-c:v","libx264","-crf","20","-pix_fmt","yuv420p","-movflags","+faststart",f"rec/{name}-{k}.mp4"],check=True); print(name,k,"done")
