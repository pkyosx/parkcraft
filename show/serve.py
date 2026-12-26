"""Sample feed with real matches: python serve.py PORT STEP_SECONDS START_STEP [match,match ...]
Each argument after the third is one table; its matches play in turn."""
import datetime as d, http.server, json, os, runpy, sys, time, urllib.parse as q
from pathlib import Path
ROOT=Path(__file__).resolve().parent; PORT,STEP,SKIP=int(sys.argv[1]),float(sys.argv[2]),int(sys.argv[3]); TABLES=[a.split(",") for a in sys.argv[4:]] or [["r16-140","r16-157"],["hearts-close","hearts-moon"]]
SCALE=STEP/1.8; INTRO,HOLD=max(1.5,4*SCALE),max(2,8*SCALE); DELAY=int(max(600,4000*SCALE)); POLL=int(max(300,2500*SCALE)); NOTICE=float(os.environ.get("NOTICE",0))
iso=lambda t:d.datetime.fromtimestamp(t,d.timezone.utc).isoformat()
G={i:json.loads((ROOT/f"games/{i}.json").read_text()) for t in TABLES for i in t}
def deal(m):
    # The recorded samples have no hands. What was passed is made up, the rest follows from the cards played.
    after=[[e["card"] for e in m["events"] if e.get("action")=="play" and e["seat"]==s] for s in(1,2,3,4)]; key=lambda c:("CDSH".index(c[-1]),"23456789TJQKA".index(c[0].replace("1","T")))
    got=[sorted(h,key=lambda c:(c[-1]!="H" and c!="QS",c))[:3] for h in after]
    before=[[c for c in after[s] if c not in got[s]]+got[(s+1)%4] for s in range(4)]
    for e in m["events"]:
        if e["action"]=="deal": e["hands"]=[sorted(h,key=key) for h in before]
        if e["action"]=="pass" and e["position"]["phase"]=="playing": e["hands"]=[sorted(h,key=key) for h in after]
for m in G.values():
    if m["game"]=="hearts" and not any(e.get("hands") for e in m["events"]): deal(m)
who={}
for n in ("ranking","ranking-hearts"): who.update({e["id"]:e for e in json.loads((ROOT/f"games/{n}.json").read_text())["standings"]})
if os.environ.get("NICE"):  # test names that are safe to show in a recording
    for e in who.values():
        if e["name"].startswith("<"): e["name"]="泡沫派"; e["author"]["name"]="Haiku 一號"
    for m in G.values():
        for p in m["participants"]: p["name"]=who[p["id"]]["name"] if p["id"] in who else p["name"]
COLOR={"opus-1":0,"sonnet-1":1,"haiku-1":2}
KINDS={f.stem:runpy.run_path(str(f)) for f in (ROOT/"games").glob("*.py")}; TITLE={k:g["TITLE"] for k,g in KINDS.items()}
def players(m):
    out=[]
    for p in m["participants"]:
        e=who.get(p["id"],dict(house=True,versions=[])); v=next((x for x in e["versions"] if x["version"]==p["version"]),e)
        out.append(dict(id=p["id"],name=p["name"],version=p["version"],house=e["house"],**({} if e["house"] else dict(model=v["model"],effort=v["effort"],author=dict(name=e["author"]["name"],look=look(e["author"]["id"]),color=COLOR[e["author"]["id"]])))))
    return out
def gap(m,i): e=m["events"][i]; return e.get("moment",{}).get("hold_ms",0)/1000+KINDS[m["game"]]["gap"](e,STEP,SCALE)
shows=[]
for n,ids in enumerate(TABLES,1):
    at=time.time()
    for k in range(40):
        m=G[ids[k%len(ids)]]; ats=[at]; t=at+INTRO
        for i in range(1,len(m["events"])): ats.append(t); t+=gap(m,i)
        if k==0 and SKIP: back=ats[min(SKIP,len(ats)-1)]-at; ats=[x-back for x in ats]; t-=back
        shows.append(dict(show=f"b{n}-{k}",table=n,m=m,ats=ats,end=ats[-1],next=ats[-1]+HOLD+STEP+NOTICE)); at=ats[-1]+HOLD+STEP+NOTICE
from isle import Isle, look
author={}
for e in who.values():
    if e["house"]: continue
    a=author.setdefault(e["author"]["id"],dict(id=e["author"]["id"],name=e["author"]["name"],color=COLOR[e["author"]["id"]],model=e["model"],record=[],avatars=[])); a["avatars"].append(e["id"])
    a["record"].append(dict(game="hearts" if e["id"].endswith("hearts") else "reversi",name=e["name"],version=e["version"],matches=e["matches"],wins=e["wins"],draws=e["draws"],losses=e["losses"]))
isle=Isle(time.time(),[s for s in shows if s["m"]["game"]=="reversi"],author,seed=int(os.environ.get("SEED",53)),extra=int(os.environ.get("CROWD",0)))
def said(s,now):
    ids={a["id"]:a["name"] for a in author.values() if any(p["id"] in a["avatars"] for p in s["m"]["participants"])}
    return [dict(id=x["id"],t=iso(x["t"]),by=ids[x["by"]],kind=x["kind"],to=None,text=x["text"]) for x in isle.speech if x["by"] in ids and x["kind"]=="aloud" and max(s["ats"][0],now-60)<x["t"]<=now] if s["m"]["game"]=="reversi" else []
from audience import Audience
audience=Audience()
ids=lambda s:[p["id"] for p in s["m"]["participants"]]
places=lambda s:list(range(len(s["m"]["participants"])))  # one avatar may sit in several places
guesses={}
def guessed(s,v,now):
    g=[(k,x) for (k,w),x in guesses.items() if w==v]; done=[(o,x) for k,x in g for o in shows if o["show"]==k and now>=o["end"]+DELAY/1000]
    right=lambda o,x:x in (o["m"]["events"][-1]["position"].get("winners") or [o["m"]["events"][-1]["position"].get("winner")])
    r=dict(show=s["show"],open=now<s["ats"][0],points=sum(right(o,x) for o,x in done),guesses=len(done))
    if now<s["end"]+DELAY/1000 and (s["show"],v) in guesses: r["mine"]=guesses[s["show"],v]
    if not r["open"]: r["seats"]=[sum(k==s["show"] and x==i+1 for (k,_),x in guesses.items()) for i in range(len(ids(s)))]
    return r
class H(http.server.BaseHTTPRequestHandler):
    def log_message(self,*a): pass
    def viewer(self): return self.headers.get("X-Test-Viewer",self.client_address[0])
    def out(self,c,b,k="application/json"):
        b=b if isinstance(b,bytes) else json.dumps(b,ensure_ascii=False).encode(); self.send_response(c); self.send_header("Content-Type",k+("; charset=utf-8" if "font" not in k and "audio" not in k else "")); self.send_header("Content-Length",str(len(b))); self.send_header("Content-Security-Policy","default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:"); self.end_headers(); self.wfile.write(b)
    def do_GET(self):
        x=q.urlparse(self.path); now=time.time()
        if x.path.startswith("/api/live") and Path(os.environ.get("FULL_FILE","/nonexistent")).exists():
            b=b'{"error":"park_full"}'; self.send_response(503); self.send_header("Retry-After",os.environ.get("RETRY","30")); self.send_header("Content-Length",str(len(b))); self.end_headers(); return self.wfile.write(b)
        if x.path=="/api/live":
            if os.environ.get("LAG"): time.sleep(float(os.environ["LAG"])*(hash(str(now))%100)/100)
            cur=[next(s for s in shows if s["table"]==n and s["next"]>now) for n in range(1,len(TABLES)+1)]
            over=sorted((s for s in shows if s["end"]+DELAY/1000<=now),key=lambda s:-s["end"])[:6]
            def came(s): # who won and with what, as in the last position
                at=s["m"]["events"][-1]["position"]; won=at["winners"] if "winners" in at else [at.get("winner")]
                return [{**p,"score":at["scores"][i],"winner":i+1 in won} for i,p in enumerate(players(s["m"]))]
            return self.out(200,dict(recent=[dict(match=s["m"]["id"],table=s["table"],kind="live",game=dict(id=s["m"]["game"],kind=s["m"]["game"],title=TITLE[s["m"]["game"]]),players=came(s),ended_at=iso(s["end"])) for s in over],schedule=[dict(show=s["show"],table=s["table"],kind="live",game=dict(id=s["m"]["game"],kind=s["m"]["game"],title=TITLE[s["m"]["game"]]),players=players(s["m"]),starts_at=iso(s["ats"][0])) for n in range(1,len(TABLES)+1) for s in [next(s for s in shows if s["table"]==n and s["ats"][0]>now)]],now=iso(now),chat=True,delay_ms=DELAY,hold_ms=int((HOLD+STEP)*1000),poll_ms=POLL,closed=os.environ.get('CLOSED','snow,market').split(','),totals=json.loads(os.environ.get('TOTALS','{}')),version=os.environ.get('VERSION',''),tables=[dict(table=s["table"],show=s["show"],kind="exhibition" if all(p["house"] for p in players(s["m"])) else "live",game=dict(id=s["m"]["game"],kind=s["m"]["game"],title=TITLE[s["m"]["game"]]),players=players(s["m"]),started_at=iso(s["ats"][0]),steps=sum(t<=now for t in s["ats"]),later=[iso(t) for t in s["ats"] if now-DELAY/1000<t<=now],ended_at=iso(s["end"]) if now>=s["end"] else None,next_at=iso(s["next"]) if now>=s["end"] else None) for s in cur]))
        if x.path.startswith("/api/story/"):
            s=next((s for s in shows if s["show"]==x.path[11:]),None)
            if not s: return self.out(404,{})
            who_=ids(s); past=[o for o in shows if o["end"]+DELAY/1000<s["ats"][0] and o["m"]["game"]==s["m"]["game"]]; won=lambda o:[o["m"]["events"][-1]["position"].get("winner") or 0] if "winners" not in o["m"]["events"][-1]["position"] else o["m"]["events"][-1]["position"]["winners"]
            ps=[]; tog=dict(matches=0,wins=[0]*len(who_),draws=0)
            for i,w in enumerate(who_):
                r=dict(id=w,version=s["m"]["participants"][i]["version"],matches=0,wins=0,draws=0,losses=0,streak=0,versions=[])
                for o in past:
                    if w not in ids(o): continue
                    k=ids(o).index(w); y=k+1 in won(o); r["matches"]+=1; r["wins" if y else "losses"]+=1; r["streak"]=max(r["streak"],0)+1 if y else min(r["streak"],0)-1; r["versions"]=sorted({*r["versions"],o["m"]["participants"][k]["version"]})
                ps.append(r)
            for o in past:
                if set(ids(o))!=set(who_): continue
                w=[who_.index(ids(o)[k-1]) for k in won(o) if k]; tog["matches"]+=1
                for k in w: tog["wins"][k]+=1
                tog["last"]=dict(match=o["m"]["id"],winners=[k+1 for k in w],versions=[o["m"]["participants"][ids(o).index(z)]["version"] for z in who_])
            return self.out(200,dict(show=s["show"],enough=10,players=ps,together=tog))
        if x.path.startswith("/api/guess/"):
            s=next((s for s in shows if s["show"]==x.path[11:]),None)
            return self.out(200,guessed(s,self.headers.get("X-Test-Viewer",self.headers.get("User-Agent")),now)) if s else self.out(404,{})
        if x.path.startswith("/api/phrases/"): return self.out(200,dict(phrases=[dict(id="go",text="加油加油！"),dict(id="wow",text="哇，好厲害！")]))
        if x.path=="/api/islands/reversi": return self.out(200,isle.view(now,iso))
        if x.path.startswith("/api/matches/"):
            m=G.get(x.path[13:]) or next((m for m in G.values() if m["id"]==x.path[13:]),None)
            return self.out(200,{**m,"cast":players(m)}) if m else self.out(404,{})
        if x.path.startswith("/api/live/"):
            name,_,rest=x.path[10:].partition("/"); s=next((s for s in shows if s["show"]==name),None)
            if not s or rest not in ("","chat"): return self.out(404,{})
            if rest: return self.out(200,audience.view(name,places(s),iso,self.viewer()))
            n=int(dict(q.parse_qsl(x.query)).get("from",0)); over=now>=s["end"]
            return self.out(200,dict(show=s["show"],**{"from":n},events=[{**e,"at":iso(t)} for e,t in list(zip(s["m"]["events"],s["ats"]))[n:] if t<=now],ended_at=iso(s["end"]) if over else None,match=s["m"]["id"] if over else None,said=said(s,now),cheers=audience.cheers(name,places(s))))
        name=x.path.lstrip("/") if "." in x.path.rsplit("/",1)[1] else "index.html"
        f=next((f for f in (ROOT/"full"/name,ROOT.parent/"web"/name) if f.is_file()),None)
        if "/" in name.removeprefix("art/").removeprefix("sounds/").removeprefix("tunes/") or not f: return self.out(404,{})
        self.out(200,f.read_bytes(),{".html":"text/html",".css":"text/css",".js":"text/javascript",".woff2":"font/woff2",".txt":"text/plain",".webp":"image/webp",".mp3":"audio/mpeg"}[f.suffix])
def do_POST(self):
    x=q.urlparse(self.path)
    if x.path.startswith("/api/guess/"):
        s=next(s for s in shows if s["show"]==x.path[11:]); now=time.time(); v=self.headers.get("X-Test-Viewer",self.headers.get("User-Agent")); seat=json.loads(self.rfile.read(int(self.headers["Content-Length"])))["seat"]
        if now>=s["ats"][0]: return self.out(409,{})
        guesses[s["show"],v]=seat; return self.out(200,guessed(s,v,now))
    name,_,what=x.path[10:].partition("/"); s=next((s for s in shows if s["show"]==name),None); size=int(self.headers.get("Content-Length",0))
    if not x.path.startswith("/api/live/") or not s or size>4000: return self.out(404,{})
    try: body=json.loads(self.rfile.read(size)); assert type(body) is dict
    except Exception: return self.out(400,{})
    code,found=audience.post(name,places(s),what,body,self.viewer()); wait=found.get("wait"); b=json.dumps(found).encode()
    self.send_response(code); self.send_header("Content-Type","application/json"); self.send_header("Content-Length",str(len(b)))
    if wait: self.send_header("Retry-After",str(wait))
    self.end_headers(); self.wfile.write(b)
H.do_POST=do_POST
http.server.ThreadingHTTPServer.request_queue_size=128  # with the usual 5, a page that asks for many files at once loses some
http.server.ThreadingHTTPServer(("127.0.0.1",PORT),H).serve_forever()
