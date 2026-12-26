"""Invented cheers and chat for serve.py. CHAT=closed shuts the chat, CHAT=busy adds an invented audience."""
import itertools, os, random, threading, time
KINDS=("heart","clap","stick"); LINES=["這步好厲害","潮汐派加油！","角落要被拿走了","我支持白棋","剛剛那步翻好多","好緊張","新來的，現在誰領先？","小章魚好可愛","再撐一下！","這場好接近"]; PEOPLE=["小魚","阿海","Momo","路過的人","貓貓","Kai"]
class Audience:
    def __init__(self): self.rooms={}; self.lock=threading.Lock(); self.ids=itertools.count(1); self.last={}; self.reports=[]; self.mode=os.environ.get("CHAT","")
    def room(self,show,players):
        r=self.rooms.setdefault(show,dict(cheers={p:dict.fromkeys(KINDS,0) for p in players},messages=[],said={},born=time.time(),fed=time.time()))
        if self.mode=="busy":
            while r["fed"]<time.time()-1.7:
                r["fed"]+=1.7; p=random.choice(players); r["cheers"][p][random.choice(KINDS)]+=random.choice([1,1,2,4,12])
                if random.random()<.55: self.add(r,random.choice(PEOPLE),random.choice(LINES),r["fed"])
        return r
    def add(self,r,name,text,t,who=""): r["messages"]=(r["messages"]+[dict(id=f"m{next(self.ids)}",t=t,name=name,text=text,who=who)])[-100:]
    def seats(self,r,players): return dict(open=True,seats=[r["cheers"][p] for p in players],said=r["said"],said_open=True)
    def cheers(self,show,players):
        with self.lock: return self.seats(self.room(show,players),players)
    def view(self,show,players,iso,who):
        with self.lock:
            r=self.room(show,players); shut=self.mode=="closed"
            return dict(open=not shut,**(dict(why="closed",note="聊天室目前關閉，比賽照常播放。") if shut else {}),kept_days=7,name_limit=20,text_limit=100,messages=[dict(id=m["id"],t=iso(m["t"]),name=m["name"],text=m["text"],**(dict(mine=True) if m["who"]==who else {})) for m in r["messages"] if (m["id"],who) not in self.reports])
    def post(self,show,players,what,body,who):
        with self.lock:
            r=self.room(show,players)
            if what=="cheers":
                n={k:body.get(k,0) for k in KINDS}
                seat=body.get("seat")
                if type(seat) is not int or not 1<=seat<=len(players) or any(type(v) is not int or not 0<=v<=50 for v in n.values()): return 400,dict(code="bad")
                for k,v in n.items(): r["cheers"][players[seat-1]][k]+=v
                return 200,self.seats(r,players)
            if what=="phrases": r["said"][body.get("phrase")]=r["said"].get(body.get("phrase"),0)+1; return 200,self.seats(r,players)
            if self.mode=="closed": return 403,dict(code="closed")
            if what=="chat":
                name,text=(str(body.get(k,"")).strip() for k in ("name","text"))
                if not 0<len(name)<=20 or not 0<len(text)<=100: return 400,dict(code="bad")
                now=time.time(); recent=[t for t in self.last.get(who,[]) if t>now-10]
                if len(recent)>=5: return 429,dict(code="slow",wait=(w:=int(recent[0]+10-now)+1),text=f"太快了，請等 {w} 秒再試。")
                self.last[who]=recent+[now]; self.add(r,name,text,now,who); return 202,{}
            if what.startswith("chat/") and what.endswith("/report"):
                i=what.split("/")[1]
                if not any(m["id"]==i for m in r["messages"]): return 404,dict(code="gone")
                self.reports.append((i,who)); return 200,{}
            return 404,dict(code="gone")
