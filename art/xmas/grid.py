"""Grid world overlays (one per place, 1200x1200, 100 = one tile). Only corners and the top edge: the middle and the bottom centre stay clear."""
import json,re
from deco import *
# the same sizes and positions as thingsOf() in show/src/grid/grid.ts
KINDS=[(r'^比賽桌','table',2,2),(r'攤|櫃台','stall',4,2),(r'拱門','building',6,1),(r'城堡|城牆|帳篷|燈塔|湯屋|冰屋|舞台|看台|小屋|鷹架|數字塔','building',5,4),(r'椅子|野餐墊|吊床|長桌','seat',3,1),(r'小船','boat',4,2),(r'看板|留言板|旗|布條|布簾','sign',2,1),(r'樹|松|潮池|溫泉池|泉源|泡泡池|溜冰場|足湯|沙坑|沙浴','nature',3,3)]
def things(names):
    ks=[next(((k,w,h) for t,k,w,h in KINDS if re.search(t,n)),('other',2,2)) for n in names]
    wide=sum(w+1 for k,w,h in ks if k not in('table','boat'))-1
    nx=(12-wide)//2; out=[]
    for k,w,h in ks:
        if k=='table': at=(5,6)
        elif k=='boat': at=(4,9)
        else: at=(nx,1); nx+=w+1
        out.append((k,at[0]*100,at[1]*100,w*100,h*100))
    return out
CORNERS=[(100,185),(1100,185),(110,1140),(1090,1140)]
PIECES={'gate':[lambda x,y:tree(x,y,1.5),lambda x,y:gifts(x,y,1.6),lambda x,y:snowman(x,y,1.5)],
 'reversi':[lambda x,y:discman(x,y,1.6),lambda x,y:gifts(x,y,1.6),lambda x,y:discman(x,y,1.4,False)],
 'hearts':[lambda x,y:heartwreath(x,y-60,2),lambda x,y:gifts(x,y,1.6),lambda x,y:snowman(x,y,1.5,'#ff6f91')],
 'lighthouse':[lambda x,y:tree(x,y,1.5),lambda x,y:gifts(x,y,1.6),lambda x,y:mound(x,y,150,34)],
 'snow':[lambda x,y:tree(x,y,1.6),lambda x,y:gifts(x,y,1.6),lambda x,y:snowman(x,y,1.5,'#6fd9c8')],
 'ninetynine':[lambda x,y:dicegift(x,y,1.7),lambda x,y:tree(x,y,1.5),lambda x,y:dicegift(x,y,1.5)]}
SKIP={('gate','jail')}
def build(root):
    world=json.load(open(root+'/internal/world/world.json'))
    for isl in world['islands']:
        if isl['id'] not in PIECES: continue
        for n,cell in enumerate(sorted(isl['cells'],key=lambda c:(c['row'],c['col']))):
            if (isl['id'],cell['id']) in SKIP: continue
            taken=things(cell['things'])
            free=[(x,y) for x,y in CORNERS if not any(x+70>tx and x-70<tx+tw and y>ty and y-170<ty+th for k,tx,ty,tw,th in taken)]
            body=lights([(20,30),(310,30),(600,30),(890,30),(1180,30)],10,72,n) if n%2==0 else ''
            start=n%max(1,len(free))
            for i,(x,y) in enumerate((free[start:]+free[:start])[:3]): body+=PIECES[isl['id']][(n+i)%3](x,y)
            # lights along the front of counters and buildings
            for k,tx,ty,tw,th in taken:
                if k in('stall','building'): body+=lights([(tx+10,ty+th-24),(tx+tw/2,ty+th-24),(tx+tw-10,ty+th-24)],8,56,n)
            yield isl['id'],cell['id'],body,taken
