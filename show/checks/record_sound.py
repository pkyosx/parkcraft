"""Records a page with the sound it really plays: python record_sound.py PORT GAME WIDTH HEIGHT SECONDS OUT.mp4
The browser records its own output. A white picture marks the instant the sound recording starts, and is cut off."""
import base64,json,re,subprocess,sys,tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright
port,game,w,h,seconds,out=sys.argv[1],sys.argv[2],int(sys.argv[3]),int(sys.argv[4]),float(sys.argv[5]),sys.argv[6]; tmp=Path(tempfile.mkdtemp())
TAP="""(()=>{const c=AudioNode.prototype.connect;let all;AudioNode.prototype.connect=function(to,...a){if(to===this.context.destination&&this instanceof GainNode){const t=this.context.createMediaStreamDestination();c.call(this,t);all??=new AudioContext().createMediaStreamDestination();c.call(all.context.createMediaStreamSource(t.stream),all);window.tapped=all.stream}return c.call(this,to,...a)}})()"""
START="""async()=>{const r=new MediaRecorder(tapped,{mimeType:'audio/webm;codecs=opus',audioBitsPerSecond:192000}),parts=[];window.stopped=new Promise(ok=>{r.ondataavailable=e=>parts.push(e.data);r.onstop=async()=>{const f=new FileReader();f.onload=()=>ok(f.result.split(',')[1]);f.readAsDataURL(new Blob(parts))}});window.recorder=r;
const s=document.createElement('div');s.style.cssText='position:fixed;inset:0;background:#fff;z-index:99';await new Promise(ok=>{r.onstart=ok;r.start()});document.body.append(s);setTimeout(()=>s.remove(),400)}"""
with sync_playwright() as p:
    b=p.chromium.launch(args=["--autoplay-policy=no-user-gesture-required"])
    c=b.new_context(viewport={"width":w,"height":h},record_video_dir=str(tmp),record_video_size={"width":w,"height":h},has_touch=w<900); c.add_init_script(TAP)
    g=c.new_page(); g.goto(f"http://127.0.0.1:{port}/{game}"); g.wait_for_selector(".stage"); g.locator("button.sound").click()
    while not g.evaluate("!!window.tapped"): g.wait_for_timeout(50)
    g.wait_for_timeout(1500)
    g.evaluate(START); g.wait_for_timeout(int(seconds*1000)+600); g.evaluate("recorder.stop()"); (tmp/"a.webm").write_bytes(base64.b64decode(g.evaluate("stopped"))); video=g.video; c.close(); film=video.path(); b.close()
found=subprocess.run(["ffmpeg","-i",film,"-vf","negate,blackdetect=d=0.1:pix_th=0.05","-an","-f","null","-"],capture_output=True,text=True).stderr
start,end=map(float,re.search(r"black_start:([\d.]+) black_end:([\d.]+)",found).groups()); skip=end-start+0.05
subprocess.run(["ffmpeg","-v","error","-y","-ss",str(start+skip),"-i",film,"-ss",str(skip),"-i",str(tmp/"a.webm"),"-map","0:v","-map","1:a","-t",str(seconds),"-c:v","libx264","-preset","veryfast","-crf","20","-pix_fmt","yuv420p","-vf","crop=trunc(iw/2)*2:trunc(ih/2)*2","-c:a","aac","-b:a","160k","-movflags","+faststart",out],check=True)
print(out,"white at",start,end)
