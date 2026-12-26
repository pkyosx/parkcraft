"""Every key moment of a reversi match, with the board as near as it gets: PORT=.. python checks/check_near.py MATCH [chromium|webkit]
The octopus stays off the discs, the scores stay whole, and a phone shows the whole board all the time."""
import json,os,sys
from playwright.sync_api import sync_playwright
mid=sys.argv[1]; engine=(sys.argv[2:] or ["chromium"])[0]; U="http://127.0.0.1:"+os.environ["PORT"]+"/replay?match="+mid
events=json.load(open(f"games/{mid}.json"))["events"]; marks=[n for n,e in enumerate(events) if (e.get("moment") or {}).get("kind") in("corner","lead","flips")]
bad=0
def want(ok,what):
    global bad; bad+=not ok; print("ok " if ok else "BAD",what,flush=True)
S="""()=>{const q=s=>document.querySelector(s),r=e=>{const b=e.getBoundingClientRect();return[b.left,b.top,b.right,b.bottom]},w=q('.wide'),g=w?q('.cells'):q('.small .board'),m=g.getScreenCTM(),
at=(x,y)=>{const p=new DOMPoint(x,y).matrixTransform(m);return[p.x,p.y]};
return{step:+q('.replay').dataset.step,over:!!q('.replay').dataset.over,size:m.a,stage:r(q('.stage')),view:w?r(q('.stage')):r(g),octo:r(q('.host svg > *')),counts:[...document.querySelectorAll('.count')].map(e=>r(e)),seen:[...document.querySelectorAll('.plate')].every(e=>getComputedStyle(e).opacity==='1'),frame:[...at(-46,-46),...at(846,846)],
discs:Array.from({length:64},(_,n)=>[...at(n%8*100+6,(n-n%8)+6),...at(n%8*100+94,(n-n%8)+94)])}}"""
S=S.replace("(n-n%8)+6","(n-n%8)/8*100+6").replace("(n-n%8)+94","(n-n%8)/8*100+94")
meet=lambda a,b:min(a[2],b[2])-max(a[0],b[0])>1 and min(a[3],b[3])-max(a[1],b[1])>1
inside=lambda a,b:a[0]>=b[0]-1 and a[1]>=b[1]-1 and a[2]<=b[2]+1 and a[3]<=b[3]+1
with sync_playwright() as p:
    b=getattr(p,engine).launch()
    for k,w,h,extra in(("desktop",1280,900,{}),("phone",390,844,{}),("calm",1280,900,dict(reduced_motion="reduce"))):
        g=b.new_context(viewport=dict(width=w,height=h),**extra).new_page(); g.set_default_timeout(15000); g.on("pageerror",lambda e:want(False,"page error "+str(e)))
        g.clock.install(); g.goto(U); g.wait_for_selector(".replay .stage"); g.clock.run_for(100); shot=set(); sizes=[]
        for n,step in enumerate(marks):
            g.locator(".track button").nth(n).evaluate("e=>e.click()"); rows=[]
            for _ in range(60):
                g.clock.run_for(130); s=g.evaluate(S)
                if s["step"]==step and not s["over"]: rows.append(s)
                if s["step"]>step or s["over"] or k=="calm" and rows: break
            e=events[step]; kind=e["moment"]["kind"]; near=max(rows,key=lambda s:s["size"]); sizes.append(near["size"]/min(s["size"] for s in rows)); wrong=set()
            for s in rows:
                if any(meet(s["octo"],d) for d in s["discs"]) and (k!="phone" or meet(s["octo"],s["view"])): wrong.add("the octopus covers a disc")
                if not all(inside(c,s["stage"]) for c in s["counts"]) or len(s["counts"])!=2 or not s["seen"]: wrong.add("a score is cut or hidden")
                if any(meet(c,s["frame"]) and (k!="phone" or meet(c,s["view"])) for c in s["counts"]): wrong.add("the board covers a score")
                if k=="phone" and not all(inside(d,s["view"]) for d in s["discs"]): wrong.add("a part of the board is out of the picture")
            want(not wrong,f"{k} step {step} {kind} {len(e.get('flipped') or [])} discs, {len(rows)} pictures, {sizes[-1]:.2f} times {sorted(wrong) or ''}")
        want(max(sizes)>1.1 if k=="desktop" else all(x<1.01 for x in sizes),f"{k}: "+("the board comes nearer" if k=="desktop" else "the board does not move"))
        # One picture of each kind, on a desktop at its nearest.
        for n,step in enumerate(marks):
            kind=events[step]["moment"]["kind"]
            if kind in shot: continue
            shot.add(kind); g.locator(".track button").nth(n).evaluate("e=>e.click()"); size=0
            for _ in range(60):
                g.clock.run_for(130); s=g.evaluate(S)
                if s["step"]==step and (k!="desktop" or s["size"]<=size*1.0001 and size and s["size"]>rest*1.05): break
                if s["step"]!=step: rest=s["size"]
                size=s["size"]
            g.locator(".stage").screenshot(path=f"shots/near-{engine}-{mid}-{k}-{kind}.png",animations="allow")
    b.close()
print("problems",bad); sys.exit(bool(bad))
