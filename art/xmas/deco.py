"""Christmas overlay pieces. Flat colours, no outlines, no ids. Coordinates are those of one place: (0,0) = bottom centre."""
G1,G2,G3='#2f9e74','#3fae8c','#57c29a'
RED,GOLD,CREAM,SNOW,SHADE='#e2445c','#ffc862','#fff4dc','#ffffff','#dbe8ff'
BULBS=['#ff5b6b','#ffd34d','#5ef2d0','#7cc4ff','#ff9be0']
def n(v): return f'{v:.1f}'.rstrip('0').rstrip('.')
def c(x,y,r,f,o=None): return f'<circle cx="{n(x)}" cy="{n(y)}" r="{n(r)}" fill="{f}"'+(f' opacity="{o}"' if o else '')+'/>'
def e(x,y,rx,ry,f,o=None): return f'<ellipse cx="{n(x)}" cy="{n(y)}" rx="{n(rx)}" ry="{n(ry)}" fill="{f}"'+(f' opacity="{o}"' if o else '')+'/>'
def r(x,y,w,h,f,rx=0): return f'<rect x="{n(x)}" y="{n(y)}" width="{n(w)}" height="{n(h)}" rx="{n(rx)}" fill="{f}"/>'
def p(d,f): return f'<path d="{d}" fill="{f}"/>'
def s(d,col,w): return f'<path d="{d}" fill="none" stroke="{col}" stroke-width="{n(w)}" stroke-linecap="round" stroke-linejoin="round"/>'
def at(x,y,k,body): return f'<g transform="translate({n(x)} {n(y)}) scale({n(k)})">{body}</g>'
def bulb(x,y,col,k=1): return c(x,y,9*k,col,.35)+c(x,y,4.8*k,col)+c(x-1.5*k,y-1.5*k,1.4*k,'#fff')
def star(x,y,R):
    import math
    pts=[(x+(R if i%2==0 else R*.45)*math.sin(i*math.pi/5), y-(R if i%2==0 else R*.45)*math.cos(i*math.pi/5)) for i in range(10)]
    return p('M'+'L'.join(f'{n(a)} {n(b)}' for a,b in pts)+'Z',GOLD)
def tree(x,y,k=1):
    """about 70 wide, 105 tall at k=1"""
    b=e(0,0,34,8,'#231b1e',.16)+r(-6,-14,12,14,'#8a5a3c',3)
    for (w,top,bot,f) in ((35,-52,-10,G1),(29,-73,-32,G2),(22,-93,-55,G3)):
        b+=p(f'M0 {top}L{w} {bot-5}Q{w+2} {bot} {w-5} {bot}Q0 {bot+8} {-w+5} {bot}Q{-w-2} {bot} {-w} {bot-5}Z',f)
    b+=s('M-12 -68Q0 -62 13 -66M-18 -44Q0 -35 20 -44',SNOW,3.5)
    for i,(a,d) in enumerate(((-20,-20),(6,-18),(22,-23),(-10,-40),(12,-47),(-6,-60),(5,-76))): b+=bulb(a,d,BULBS[i%5],.8)
    return at(x,y,k,b+star(0,-98,12))
def box(x,y,w,h,f,rib):
    return r(x,y-h,w,h,f,3)+r(x-2,y-h-4,w+4,8,f,3)+r(x+w/2-3,y-h-4,6,h+4,rib)+e(x+w/2-5,y-h-7,6,3.5,rib)+e(x+w/2+5,y-h-7,6,3.5,rib)+c(x+w/2,y-h-5,3,rib)
def gifts(x,y,k=1):
    """about 70 wide, 45 tall"""
    return at(x,y,k,e(0,0,40,7,'#231b1e',.16)+box(-34,-2,30,32,RED,GOLD)+box(2,-1,32,22,'#6fd9c8',CREAM)+box(-12,1,23,17,'#9b7ad0','#ff9be0'))
def snowman(x,y,k=1,scarf=RED):
    """about 44 wide, 72 tall"""
    b=e(0,0,26,6,'#231b1e',.16)+c(0,-20,21,SHADE)+c(-2,-22,19,SNOW)+c(0,-50,15,SHADE)+c(-1,-51,14,SNOW)
    b+=s('M-22 -38L-10 -32M22 -44L10 -34','#8a5a3c',3)
    b+=c(-5,-54,2.2,'#2a2440')+c(5,-54,2.2,'#2a2440')+p('M0 -50L13 -47L0 -45Z','#ff8a3d')
    b+=s('M-12 -39Q0 -33 12 -39',scarf,7)+s('M8 -36L12 -23',scarf,7)+c(0,-24,2.4,'#2a2440')+c(0,-15,2.4,'#2a2440')
    b+=r(-9,-72,18,11,'#6d4590',3)+r(-13,-64,26,5,'#4b2f6e',2.5)
    return at(x,y,k,b)
def wreath(x,y,R=20):
    import math
    w=R*.42; b=f'<circle cx="{n(x)}" cy="{n(y)}" r="{n(R)}" fill="none" stroke="{G1}" stroke-width="{n(w)}"/>'
    for i in range(12):
        a=i*math.pi/6; b+=c(x+R*math.cos(a),y+R*math.sin(a),w*.52,G2 if i%2 else G3)
    for i,a in enumerate((-2.6,-1.6,-.5,.6,2.5)): b+=c(x+R*math.cos(a),y+R*math.sin(a),max(2.6,R*.11),GOLD if i%2 else RED)
    k=R/20
    return b+at(x,y+R,k,p('M0 0L-13 -7V7ZM0 0L13 -7V7Z',RED)+s('M-2 2L-7 14M2 2L7 14',RED,4)+c(0,0,4,'#c2324c'))
def lights(pts,sag=12,step=24,start=0):
    """draped wire through pts, bulbs hung about every `step` units"""
    d=f'M{n(pts[0][0])} {n(pts[0][1])}'; bs=''; i=start
    for (x0,y0),(x1,y1) in zip(pts,pts[1:]):
        mx,my=(x0+x1)/2,(y0+y1)/2+sag*2
        d+=f'Q{n(mx)} {n(my)} {n(x1)} {n(y1)}'
        m=max(2,round(((x1-x0)**2+(y1-y0)**2)**.5/step))
        for j in range(m):
            t=(j+.5)/m
            bx=(1-t)**2*x0+2*(1-t)*t*mx+t*t*x1; by=(1-t)**2*y0+2*(1-t)*t*my+t*t*y1
            bs+=bulb(bx,by+6,BULBS[i%5]); i+=1
    return s(d,'#2c6b57',3)+bs
def snow(x0,x1,y,h=9,drip=7):
    """snow lying on a flat top from x0 to x1 at height y"""
    m=max(2,round((x1-x0)/22)); w=(x1-x0)/m
    d=f'M{n(x0)} {n(y+2)}Q{n(x0)} {n(y-h)} {n(x0+h)} {n(y-h)}H{n(x1-h)}Q{n(x1)} {n(y-h)} {n(x1)} {n(y+2)}'
    for j in range(m):
        a=x1-j*w; dd=drip*(1 if j%2 else .35)
        d+=f'Q{n(a-w/2)} {n(y+dd*2)} {n(a-w)} {n(y+2)}'
    return p(d+'Z',SNOW)
def gable(ax,ay,hw,hh,t=.55):
    """snow on the top part of a pointed roof: apex, half width and height of the roof"""
    w,h=hw*t,hh*t
    return p(f'M{n(ax)} {n(ay-3)}L{n(ax+w+3)} {n(ay+h)}Q{n(ax+w*.66)} {n(ay+h+9)} {n(ax+w*.34)} {n(ay+h-1)}Q{n(ax)} {n(ay+h+10)} {n(ax-w*.34)} {n(ay+h-1)}Q{n(ax-w*.66)} {n(ay+h+9)} {n(ax-w-3)} {n(ay+h)}Z',SNOW)
def mound(x,y,w,h=10): return p(f'M{n(x-w/2)} {n(y)}Q{n(x-w/2)} {n(y-h)} {n(x-w/6)} {n(y-h*.8)}Q{n(x+w/8)} {n(y-h*1.5)} {n(x+w/3)} {n(y-h*.7)}Q{n(x+w/2)} {n(y-h*.6)} {n(x+w/2)} {n(y)}Q{n(x)} {n(y+h*.45)} {n(x-w/2)} {n(y)}Z',SNOW)
def signpost(x,y,k=1):
    """gingerbread man on a candy striped post with two arrow boards, about 70 wide, 110 tall"""
    b=e(0,0,22,6,'#231b1e',.16)+r(-5,-70,10,70,CREAM,3)
    for yy in (-62,-46,-30,-14): b+=p(f'M-5 {yy}L5 {yy-7}V{yy+1}L-5 {yy+8}Z',RED)
    b+=p('M-30 -68H26L36 -59L26 -50H-30Z','#8f5f40')+p('M30 -46H-24L-34 -37L-24 -28H30Z','#c18457')
    b+=s('M-22 -59H18M-16 -37H20',CREAM,3.5)+snow(-30,26,-68,5,3)
    d='#c8804a'
    man=s('M-17 -16L17 -16M0 -10L-11 7M0 -10L11 7',d,10)+e(0,-10,9,11,d)+c(0,-28,12,d)
    man+=c(-4,-30,1.8,'#3a1d10')+c(4,-30,1.8,'#3a1d10')+s('M-4 -24Q0 -21 4 -24','#fff',2)+c(0,-12,2.3,RED)+c(0,-5,2.3,G3)+s('M-17 -19V-13M17 -19V-13','#fff',2)
    return at(x,y,k,b+at(0,-78,1,man))
def glow(key,x,y,r,o):
    """warm light that fades to nothing at its edge; the one piece that needs an id"""
    stops=''.join(f'<stop offset="{at_}" stop-color="#ffe08a" stop-opacity="{n2}"/>' for at_,n2 in (('0',o),('.55',round(o*.55,2)),('1',0)))
    return f'<radialGradient id="{key}">{stops}</radialGradient><circle cx="{n(x)}" cy="{n(y)}" r="{n(r)}" fill="url(#{key})"/>'
def herotree(x,y,k=2.4):
    """the one large tree: warm glow behind, gold garlands, about 170 x 260 at k=2.4"""
    b=glow('tree-glow',0,-55,36,.6)+tree(0,0,1)
    b+=s('M-22 -72Q2 -58 17 -70M-28 -50Q4 -32 29 -48M-33 -24Q0 -4 34 -22',GOLD,1.8)
    for i,(a,d) in enumerate(((-2,-84),(-13,-58),(14,-64),(-28,-27),(4,-37),(28,-14),(-10,-12),(12,-3),(-30,-6),(20,-36))): b+=bulb(a,d,BULBS[(i+1)%5],.62)
    b+=glow('star-glow',0,-98,19,.85)+star(0,-98,13)
    return at(x,y,k,b)
def canopy(x,y,R,start=0):
    """bulbs on a round tree crown"""
    pts=((-.7,-.1),(-.35,.35),(0,.05),(.35,.45),(.68,.05),(-.3,-.45),(.3,-.35),(0,.68),(0,-.7))
    return ''.join(bulb(x+a*R,y+b*R,BULBS[(i+start)%5]) for i,(a,b) in enumerate(pts))
def pine(x,y,k=1,top=False):
    """bulbs on an existing pine whose foot is at (x,y)"""
    b=''.join(bulb(x+a*k,y+d*k,BULBS[i%5],.8*k) for i,(a,d) in enumerate(((-22,-27),(2,-22),(23,-31),(-9,-48),(13,-55),(-5,-68),(3,-84))))
    return b+(star(x,y-102*k,11*k) if top else '')
def heartwreath(x,y,k=1):
    """heart shaped wreath, about 48 wide at k=1"""
    import math
    b=''
    for i in range(20):
        t=i*math.pi/10
        b+=c(16*math.sin(t)**3*1.35,-(13*math.cos(t)-5*math.cos(2*t)-2*math.cos(3*t)-math.cos(4*t))*1.35,6.5,(RED,'#ff6f91','#c2324c')[i%3])
    b+=c(-19,-11,3,CREAM)+c(19,-11,3,CREAM)+c(-12,8,3,GOLD)+c(12,8,3,GOLD)
    b+=p('M0 -7L-12 -14V0ZM0 -7L12 -14V0Z',G1)+c(0,-7,3.5,G2)
    return at(x,y,k,b)
def discman(x,y,k=1,dark=True):
    """a snowman made of two reversi discs, one side black and one white"""
    a,b_=('#322b56','#4b4279') if dark else ('#fff8ea','#eaddc2')
    o,o2=('#fff8ea','#eaddc2') if dark else ('#322b56','#4b4279')
    eye='#fff8ea' if not dark else '#2a2440'
    b=e(0,0,26,6,'#231b1e',.16)+c(0,-19,21,'#1a1630' if dark else '#d9cfb8')+c(0,-22,20,a)+c(0,-22,13,b_)
    b+=c(0,-53,16,'#d9cfb8' if dark else '#1a1630')+c(0,-55,15,o)
    b+=c(-5,-58,2.2,eye)+c(5,-58,2.2,eye)+p('M0 -54L12 -51L0 -49Z','#ff8a3d')
    b+=s('M-13 -41Q0 -35 13 -41',RED,7)+s('M8 -38L12 -25',RED,7)
    return at(x,y,k,b)
def dicegift(x,y,k=1):
    """two presents wrapped like dice"""
    def die(dx,w,f,dot,rib):
        b=r(dx,-w,w,w,f,6)+r(dx+w/2-2.5,-w,5,w,rib)+e(dx+w/2-5,-w-3,6,3.5,rib)+e(dx+w/2+5,-w-3,6,3.5,rib)
        for a,bb in ((.22,.25),(.78,.25),(.22,.75),(.78,.75)): b+=c(dx+a*w,-w+bb*w,w*.08,dot)
        return b
    return at(x,y,k,e(0,0,36,7,'#231b1e',.16)+die(-31,32,'#fffdf6','#4b2f6e',RED)+die(5,25,RED,'#fffdf6',GOLD))
def boardsnow(): return snow(-170,-36,-261,7,3)
def halo(x,y,R): return c(x,y,R,'#ffe08a',.2)+c(x,y,R*.72,'#ffe08a',.2)
def dicetree(x,y,k=1):
    """a tree of dice presents: rows of 4, 3, 2, 1; about 132 x 170"""
    b=halo(0,-70,58)+e(0,0,72,9,'#231b1e',.16)
    faces=('#fffdf6',G1,RED,G2)
    n_=0
    for row,cnt in enumerate((4,3,2,1)):
        yy=-32*row
        for j in range(cnt):
            x0=-16*cnt+32*j; f=faces[n_%4]; dot='#4b2f6e' if f=='#fffdf6' else '#fffdf6'
            b+=r(x0+1,yy-31,30,31,f,6)
            pips=(((15,15),),((8,8),(22,23)),((8,8),(15,15),(22,23)),((8,8),(22,8),(8,23),(22,23)))[(n_+row)%4]
            for a,d in pips: b+=c(x0+a,yy-31+d,3.2,dot)
            n_+=1
    for i,(a,yy) in enumerate(((-64,-32),(-48,-64),(-32,-96),(64,-32),(48,-64),(32,-96),(0,-32))): b+=bulb(a,yy,BULBS[i%5],1.1)
    return at(x,y,k,b+star(0,-146,22))
