"""Films a whole-match page without test marks: python record_replay.py MATCH NAME [MARK]. Start, a key moment, then the end, at normal speed on both layouts."""
import os,subprocess,sys,tempfile,time
from playwright.sync_api import sync_playwright
mid,name=sys.argv[1:3]; mark=int((sys.argv[3:] or [0])[0]); U="http://127.0.0.1:"+os.environ["PORT"]+"/replay?match="+mid
with sync_playwright() as p, tempfile.TemporaryDirectory() as rec:
    b=p.chromium.launch(); pages={}
    for k,w,h,scale in(("桌面",1280,800,1),("手機寬度",390,844,2)):
        c=b.new_context(viewport=dict(width=w,height=h),record_video_dir=rec,record_video_size=dict(width=w,height=h)); g=c.new_page(); t=time.time(); g.goto(U); g.wait_for_selector(".replay"); pages[k]=(g,time.time()-t,scale)
    wait=lambda ms:pages["桌面"][0].wait_for_timeout(ms)
    wait(9000); [g.locator(".track button").nth(mark).click() for g,*_ in pages.values()]; wait(12000); [g.locator(".track button").last.click() for g,*_ in pages.values()]
    for g,*_ in pages.values(): g.wait_for_selector(".replay[data-over]",timeout=30000)
    wait(5000)
    for k,(g,lead,scale) in pages.items():
        v=g.video.path(); g.context.close(); subprocess.run(["nice","-n","19","ffmpeg","-v","error","-y","-ss",f"{lead:.2f}","-i",str(v),"-vf",f"scale=iw*{scale}:-2:flags=lanczos","-c:v","libx264","-crf","20","-pix_fmt","yuv420p","-movflags","+faststart",f"rec/{name}-{k}.mp4"],check=True); print(name,k,"done")
