"""Invented island life for serve.py: who walks where, sits, queues and talks. Only the matches at the tables are real."""
import heapq, json, math, pathlib, random
PARTS=json.loads((pathlib.Path(__file__).parent/"../internal/looks/looks.json").read_text())["fields"]
def look(id):
    R=random.Random(id); out={}
    for f in PARTS:
        ids=[p["id"] for p in f["parts"]]
        if f["id"] in("sex","outfit") or f["id"]!="hair" and "none" in ids and R.random()<.65: continue
        if f["id"]=="skin": ids=ids[:6] if out["kind"]=="person" else ids[6:]
        out[f["id"]]=[R.choice(ids)] if f.get("many") else R.choice(ids)
    return out
CW,CH,SPEED=425,235,72
CELLS=[("garden","花園",0,0,"grass","樹蔭下有幾張椅子，適合休息。"),("gate","城堡大門",1,0,"stone","城堡的正門，門後就是比賽舞台。"),("yard","城牆迴廊",2,0,"stone","掛滿燈串的石板地。"),
("signup","報名處",0,1,"stone","想比賽的居民在這裡排隊。"),("table-a","草地棋桌",1,1,"grass","草地上的比賽桌。"),("table-b","樹蔭棋桌",2,1,"grass","草地上的比賽桌。"),("snacks","點心攤",3,1,"sand","賣飲料和爆米花。"),
("dock","碼頭",0,2,"dock","小船在這裡靠岸。"),("table-c","海邊棋桌",1,2,"grass","靠海的比賽桌。"),("beach","沙灘",2,2,"sand","聽得到海浪的沙灘。")]
AT={c[0]:(c[2],c[3]) for c in CELLS}; BY={v:k for k,v in AT.items()}
CHAIRS=[("garden",.36,.64),("garden",.72,.64),("beach",.36,.64),("beach",.72,.64)]
OPEN=[(u,v) for v in (.45,.93) for u in (.14,.38,.62,.86)]
SLOTS={k:OPEN for k in AT}; SLOTS.update({k:[(.07,.58),(.93,.58),(.07,.95),(.93,.95)] for k in ("table-a","table-b","table-c")}); SLOTS.update({k:[(u,.95 if k=="beach" else .76) for u in (.14,.38,.62,.86)] for k in ("gate","garden","beach","yard")}); SLOTS.update(signup=[(u,.95) for u in (.1,.28,.72,.9)],snacks=[(u,.95) for u in (.06,.35,.6,.94)])
MORE=[("wave","小浪",3,"claude-sonnet-5-6"),("shell","貝殼",4,"gpt-6.1-sol"),("north","北風",5,"claude-opus-5-6"),("mint","薄荷",7,"gpt-6.1-luna"),("lamp","夜燈",6,"claude-haiku-5-5"),("tofu","豆花",8,"gpt-6.1-terra"),("cloud","雲朵",9,"claude-fable-5-2")]
ALOUD=["今天的海好藍。","有人要一起去看第一桌嗎？","我剛剛那場差一點就贏了。","爆米花還是熱的！","等一下換我上場。","這一局角落很關鍵。","坐一下再走。","新版本好像穩一點了。","你們覺得先搶邊線好嗎？"]
QUIET=["我猜白棋會贏。","等一下跟你說我的開局。","別告訴別人，我在練新招。","那張椅子最舒服。"]
PLAY=["嗯，這一步要想一下。","我的化身今天很專心。","先守住角落。","別急，慢慢來。","這步我也沒料到。"]
def world(c,u,v): x,y=AT[c]; return ((x+u)*CW,(y+v)*CH)
def path(a,b):
    """Straight lanes along the front of each cell; changing rows happens at its left edge."""
    (c0,u0,v0),(c1,u1,v1)=a,b; seen={c0:None}; line=[c0]
    for c in line:
        x,y=AT[c]
        for d in ((1,0),(-1,0),(0,1),(0,-1)):
            n=BY.get((x+d[0],y+d[1]))
            if n and n not in seen: seen[n]=c; line.append(n)
    way=[c1]
    while seen[way[-1]]: way.append(seen[way[-1]])
    way.reverse(); pts=[a]; lane=.96
    if c0==c1: return [a,b]
    pts.append((c0,u0,lane))
    for p,n in zip(way,way[1:]):
        dx=AT[n][0]-AT[p][0]
        if dx: pts.append((n,0.0 if dx>0 else 1.0,lane))
        else: pts+=[(p,.05,lane),(n,.05,lane)]
    return pts+[(c1,u1,lane),b]
class Isle:
    def __init__(self,start,shows,author,seed=7,length=1500,extra=0):
        R=random.Random(seed); self.start=start; tables=sorted({s["table"] for s in shows}); spots=["table-a","table-b","table-c"]
        self.tables=dict(zip(spots,(tables+[n for n in range(1,9) if n not in tables and n!=2])[:3])); where={n:c for c,n in self.tables.items() if n}
        self.places=[dict(id=c,kind="table",cell=c,at=[.5,.62],name=f"比賽桌 {k}",table=n,seats=[[.27,.68],[.73,.68]]) for k,(c,n) in enumerate(self.tables.items(),1)]
        self.places+=[dict(id=f"chair-{i}",kind="chair",cell=c,at=[u,v],name="椅子") for i,(c,u,v) in enumerate(CHAIRS)]
        self.places+=[dict(id="signup",kind="signup",cell="signup",at=[.5,.66],name="報名處",needs=2),dict(id="drinks",kind="drinks",cell="snacks",at=[.27,.74],name="飲料"),dict(id="popcorn",kind="popcorn",cell="snacks",at=[.73,.74],name="爆米花")]
        self.who=[dict(id=a["id"],name=a["name"],color=a["color"],model=a["model"],record=a["record"]) for a in author.values()]+[dict(id=i,name=n,color=c,model=m,record=[]) for i,n,c,m in MORE]
        self.who+=[dict(id=f"guest-{n}",name=f"訪客 {n}",color=n%10,model="claude-haiku-5-5",record=[]) for n in range(1,extra+1)]
        busy={w["id"]:[] for w in self.who}
        for s in shows:
            for seat,p in enumerate(s["m"]["participants"]):
                a=next((a["id"] for a in author.values() if p["id"] in a["avatars"]),None)
                if a: busy[a].append((s["ats"][0],s["end"]+3,where[s["table"]],seat))
        for b in busy.values(): b.sort()
        taken={}; self.track={}; self.hold={w["id"]:[] for w in self.who}; end=start+length; queue=[]
        def free(c,t,until):
            for u,v in R.sample(SLOTS[c],len(SLOTS[c])):
                if taken.get((c,u,v),0)<=t: taken[c,u,v]=until; return (c,u,v)
        for n,w in enumerate(self.who):
            i=w["id"]
            if i in ("tofu","cloud"):
                c,u,v=CHAIRS[0] if i=="tofu" else CHAIRS[2]; taken[c,u,v]=end*2; self.track[i]=[dict(t=start-60,cell=c,at=[u,v],do="rest",place="chair-0" if i=="tofu" else "chair-2")]; continue
            s=None
            for _ in range(20): s=s or free(R.choice(list(SLOTS)),start-60,start+R.uniform(1,12))
            s=s or (R.choice(list(SLOTS)),R.uniform(.05,.95),R.uniform(.6,.95))
            self.track[i]=[dict(t=start-60,cell=s[0],at=[s[1],s[2]],do="stand")]
            heapq.heappush(queue,(start if busy[i] else start+R.uniform(1,12),n,i,s))
        def go(i,s,to,t):
            pts=path(s,to); T=self.track[i]
            for p,q in zip(pts,pts[1:]):
                d=math.dist(world(*p),world(*q))
                if d<1: continue
                T.append(dict(t=t,cell=p[0],at=[p[1],p[2]],do="walk")); t+=d/SPEED
            return t
        while queue:
            t,n,i,s=heapq.heappop(queue)
            if t>end: continue
            T=self.track[i]; put=lambda at,s,do,**k:T.append(dict(t=at,cell=s[0],at=[s[1],s[2]],do=do,**k)); nxt=next((b for b in busy[i] if b[1]>t+1),None)
            if nxt and nxt[0]-t<45:
                a,b,c,seat=nxt; to=(c,.27 if seat==0 else .73,.7); at=go(i,s,to,t); put(at,to,"stand"); put(max(at,a),to,"play",place=c); put(b,to,"stand"); heapq.heappush(queue,(b+1.5,n,i,to)); continue
            pick=R.choice(["sit","drinks","popcorn","signup","watch","watch","stroll","stroll"]); stay=R.uniform(10,24); far=t+30
            if pick=="sit":
                c=next((k for k,x in enumerate(CHAIRS) if taken.get(x,0)<=t),None)
                if c is not None: to=CHAIRS[c]; at=go(i,s,to,t); taken[to]=at+stay; put(at,to,"sit",place=f"chair-{c}"); heapq.heappush(queue,(at+stay,n,i,to)); continue
                pick="stroll"
            cell={"drinks":"snacks","popcorn":"snacks","signup":"signup","watch":R.choice(["table-a","table-b"])}.get(pick) or R.choice(list(SLOTS)); to=free(cell,t,far+stay)
            if not to: heapq.heappush(queue,(t+3,n,i,s)); continue
            at=go(i,s,to,t); put(at,to,"queue" if pick=="signup" else "watch" if pick=="watch" else "stand",**({"place":cell} if pick=="watch" else {})); taken[to]=at+stay
            if pick in("drinks","popcorn"): self.hold[i].append((at+2,at+50,pick))
            heapq.heappush(queue,(at+stay,n,i,to))
        self.speech=[]; t=start+3; last={}
        while t<end:
            still={}
            for w in self.who:
                p=self.now(w["id"],t)
                if p["do"] not in("walk","rest") and last.get(w["id"],0)<t-14: still.setdefault(p["cell"],[]).append((w,p["do"]))
            rooms=[g for g in still.values()]
            if rooms:
                g=R.choice(rooms); (w,do)=R.choice(g); others=[x for x,_ in g if x is not w]; hush=others and do!="play" and R.random()<.7; to=R.choice(others) if hush else None
                self.speech.append(dict(id=f"s{len(self.speech)}",t=t,by=w["id"],kind="whisper" if hush else "aloud",to=to["id"] if hush else None,text=R.choice(QUIET if hush else PLAY if do=="play" else ALOUD))); last[w["id"]]=t
            t+=R.uniform(2.2,5)
    def now(self,i,t):
        T=self.track[i]; k=0
        for n,p in enumerate(T):
            if p["t"]<=t: k=n
            else: break
        return T[k]
    def view(self,now,iso,name="黑白棋島",back=25):
        def cut(T):
            first=max([n for n,p in enumerate(T) if p["t"]<=now-back] or [0]); out=[]
            for p in T[first:]:
                out.append({**p,"t":iso(p["t"])})
                if p["t"]>now and p["do"]!="walk": break
                if p["t"]<=now and p["do"]!="walk" and p is T[-1]: break
                if p["t"]<=now and p["do"]!="walk" and T[T.index(p)+1]["t"]>now: break
            return out
        return dict(island=dict(id="reversi",name=name,cols=4,rows=3,cells=[dict(id=c,name=n,col=x,row=y,ground=g,about=a) for c,n,x,y,g,a in CELLS],places=self.places),
            residents=[dict(id=w["id"],name=w["name"],kind="ai",color=w["color"],model=w["model"],effort="low",look=look(w["id"]),record=w["record"],track=cut(self.track[w["id"]]),holding=[dict(item=k,**{"from":iso(a),"until":iso(b)}) for a,b,k in self.hold[w["id"]] if a<=now+1 and b>now-back]) for w in self.who],
            speech=[{**s,"t":iso(s["t"])} for s in self.speech if now-60<s["t"]<=now])
