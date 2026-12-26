"""One match in, one recap video out, without sound:
    uv run --no-project --with playwright==1.61.0 python recap_video.py ADDRESS MATCH OUT.mp4 [wide|tall]
ADDRESS is where the park is open, such as http://127.0.0.1:18750. wide is 1280x720, tall is 720x1280."""
import glob,os,subprocess,sys,tempfile,time
from playwright.sync_api import sync_playwright
address,match,out=sys.argv[1:4]; tall=sys.argv[4:]==["tall"]; w,h=(720,1280) if tall else (1280,720); scale=720/405 if tall else 1
CSS="header,.bar,.scenes,.recap .message{display:none!important}body{padding:0;overflow:hidden}.cut .stage,.cut::after{width:100%!important;max-width:none;border-radius:0!important}"+(".cut .stage{min-height:100vh;align-content:center}.cut .stage .places{bottom:calc(110px + (100vh - 511px)/2)}" if tall else "")
# The full browser records its window, which is smaller than the page; only the shell records the whole page.
found=glob.glob(os.path.expanduser("~/Library/Caches/ms-playwright/chromium_headless_shell-*/*/chrome-headless-shell"))
with tempfile.TemporaryDirectory() as rec, sync_playwright() as p:
    b=p.chromium.launch(executable_path=max(found)); c=b.new_context(viewport=dict(width=round(w/scale),height=round(h/scale)),device_scale_factor=scale,record_video_dir=rec,record_video_size=dict(width=w,height=h) if not tall else dict(width=405,height=720))
    g=c.new_page(); t=time.time(); g.add_init_script("addEventListener('DOMContentLoaded',()=>{const s=document.createElement('style');s.textContent="+repr(CSS)+";document.head.append(s)})")
    g.goto(f"{address}/recap?match={match}"); g.wait_for_selector(".recap",timeout=15000); lead=time.time()-t; total=int(g.locator(".recap").get_attribute("data-total"))/1000
    # The page's own security policy forbids wait_for_function.
    end=time.time()+90
    while time.time()<end and (now:=int(g.locator(".recap").get_attribute("data-time")))<total*1000: g.wait_for_timeout(100)
    assert now>=total*1000,"the recap did not end"
    g.wait_for_timeout(1000)
    v=g.video.path(); c.close()
    subprocess.run(["nice","-n","19","ffmpeg","-v","error","-y","-ss",f"{lead:.2f}","-i",str(v),"-t",f"{total+.8:.2f}","-vf",f"scale={w}:{h}:flags=lanczos","-c:v","libx264","-crf","18","-pix_fmt","yuv420p","-r","30","-movflags","+faststart",out],check=True)
print(out,f"{total}s",f"{w}x{h}")
