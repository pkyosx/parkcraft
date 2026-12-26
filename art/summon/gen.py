import math, os
OUT=os.path.join(os.path.dirname(os.path.abspath(__file__)),'../../web/art/summon')
os.makedirs(OUT,exist_ok=True)
K=0.34  # ground flattening
def n(v): 
    s=f'{v:.1f}'; return s[:-2] if s.endswith('.0') else s
def el(cx,cy,rx,ry,fill,op=None,extra=''):
    return f'<ellipse cx="{n(cx)}" cy="{n(cy)}" rx="{n(rx)}" ry="{n(ry)}" fill="{fill}"'+(f' opacity="{op}"' if op else '')+extra+'/>'
def ring(r,color,w,op=None,dash=''):
    return f'<ellipse rx="{r}" ry="{n(r*K)}" fill="none" stroke="{color}" stroke-width="{w}"'+(f' opacity="{op}"' if op else '')+(f' stroke-dasharray="{dash}" stroke-linecap="round"' if dash else '')+'/>'
def pt(r,a): return (r*math.cos(a), r*math.sin(a)*K)
def star8(r1,r2,a0):
    p=[pt(r1 if i%2==0 else r2, a0+i*math.pi/8) for i in range(16)]
    return 'M'+'L'.join(f'{n(x)} {n(y)}' for x,y in p)+'Z'
def spark(x,y,r,fill,op=None):
    q=r*0.22
    d=f'M{n(x)} {n(y-r)}Q{n(x+q)} {n(y-q)} {n(x+r*0.78)} {n(y)}Q{n(x+q)} {n(y+q)} {n(x)} {n(y+r)}Q{n(x-q)} {n(y+q)} {n(x-r*0.78)} {n(y)}Q{n(x-q)} {n(y-q)} {n(x)} {n(y-r)}Z'
    return f'<path d="{d}" fill="{fill}"'+(f' opacity="{op}"' if op else '')+'/>'
def svg(vb,body):
    w,h=vb.split()[2:]
    return f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{vb}" width="{w}" height="{h}">{body}</svg>\n'

def circle(lit):
    b=[]
    if lit:
        b+= [el(0,0,200,68,'#ffe7a3','.28'), el(0,0,185,63,'#ffe7a3','.38'), el(0,0,168,57,'#8d6be0'), el(0,0,128,43.5,'#a98bf0'), el(0,0,70,23.8,'#d9c6ff')]
        line,soft,dot,core='#ffe58a','#fff8dc','#fff8dc','#fff8dc'
    else:
        b+= [el(0,0,168,57,'#6d5f99','.72'), el(0,0,128,43.5,'#7d70a8','.7')]
        line,soft,dot,core='#c9bde6','#b3a6d6','#c9bde6','#b3a6d6'
    b+=[ring(157,line,9 if lit else 6), ring(128,soft,4, None)]
    b.append(f'<path d="{star8(124,80,-math.pi/2)}" fill="none" stroke="{line}" stroke-width="{7 if lit else 4}" stroke-linejoin="round"/>')
    # eight suckers, one for each arm
    for i in range(8):
        x,y=pt(143,i*math.pi/4+math.pi/8)
        b.append(el(x,y,10,6,dot)); 
        if lit: b.append(el(x,y,4,2.4,'#ffb85c'))
    b.append(ring(58,soft,4,None,'2 16'))
    b.append(spark(0,0,26 if lit else 17,core))
    if lit:
        # motes that have lifted off the ground
        for x,y,r,c in [(-176,-44,17,'#fff3b0'),(170,-58,21,'#fff3b0'),(-128,-84,10,'#ffffff'),(122,-22,9,'#ffffff'),(188,4,8,'#bff3e6'),(-190,14,9,'#bff3e6'),(60,60,9,'#fff3b0')]:
            b.append(spark(x,y,r+3,'#8d6be0')); b.append(spark(x,y,r,c))
    return svg('-205 -110 410 185',''.join(b))

def flash():
    b=[]
    def beam(bw,tw,top,fill,op):
        b.append(f'<path d="M{-bw} -12Q0 8 {bw} -12L{tw} {top}Q0 {top-36} {-tw} {top}Z" fill="{fill}" opacity="{op}"/>')
    beam(112,152,-330,'#fff1b8','.3'); beam(80,108,-345,'#fff6d0','.4'); beam(44,58,-355,'#fffdf2','.6')
    b.append(el(0,-160,128,150,'#fff6d0','.3'))
    b.append(el(0,-160,88,112,'#fffdf2','.45'))
    # short rays bursting round the middle
    for i,a in enumerate([-90,-135,-45,-175,-5,150,30]):
        a=math.radians(a); c,s=math.cos(a),math.sin(a)
        x1,y1,x2,y2=c*138,-165+s*140,c*176,-165+s*172
        y2=min(y2,-14); y1=min(y1,-26)
        b.append(f'<path d="M{n(x1)} {n(y1)}L{n(x2)} {n(y2)}" stroke="#ffd966" stroke-width="13" stroke-linecap="round"/>')
    for x,y,r in [(-112,-300,30),(120,-268,22),(-150,-130,18),(150,-105,26),(52,-340,16),(-96,-48,14),(104,-30,12)]:
        b.append(spark(x,y,r+4,'#ffc95c')); b.append(spark(x,y,r,'#fffdf2'))
    return svg('-190 -390 380 390',''.join(b))

def puff(circles,fill,shade):
    out=''.join(el(x+4,y+8,r,r,shade) for x,y,r in circles)
    out+=''.join(el(x,y,r,r,fill) for x,y,r in circles)
    return out
def smoke():
    b=[]
    # a fat round cloud at the feet and little ones hopping away
    main=[(-80,-52,48),(-34,-86,60),(34,-90,56),(82,-54,46),(30,-46,46),(-30,-44,44),(0,-132,48)]
    b.append(puff(main,'#efe8ff','#c3b2ee'))
    for x,y,r in [(-52,-108,20),(16,-150,17),(58,-108,13)]: b.append(el(x,y,r,r*0.8,'#ffffff'))
    b.append(puff([(-128,-150,22),(-108,-166,17),(-102,-142,16)],'#d6f4ee','#9fd8d0'))
    b.append(puff([(112,-178,25),(134,-164,17),(92,-160,15)],'#fff0c4','#f2cf7e'))
    b.append(puff([(-16,-238,19),(2,-246,14),(8,-228,13)],'#e2f0ff','#aecbf0'))
    # a spring that went boing, and a curl
    b.append('<path d="M44 -184q28 -6 14 -20q-24 -6 -6 -22q30 -6 14 -22q-18 -10 2 -24" fill="none" stroke="#8d6be0" stroke-width="9" stroke-linecap="round"/>')
    b.append('<path d="M-70 -206c-6 -16 -32 -10 -26 8c8 24 50 12 40 -18c-10 -32 -68 -24 -62 14" fill="none" stroke="#5fc4bb" stroke-width="9" stroke-linecap="round"/>')
    for x,y,r,c in [(-150,-92,19,'#ffc95c'),(142,-112,22,'#ffc95c'),(46,-272,17,'#ffc95c'),(-52,-270,11,'#8d6be0'),(152,-226,12,'#5fc4bb')]:
        b.append(spark(x,y,r,c))
    for x,y,a,c in [(-132,-228,30,'#ffc95c'),(118,-252,-35,'#8d6be0'),(-164,-40,-20,'#5fc4bb'),(166,-48,40,'#7fb2f0')]:
        b.append(f'<rect x="{x-9}" y="{y-5}" width="18" height="10" rx="4" fill="{c}" transform="rotate({a} {x} {y})"/>')
    return svg('-180 -300 360 300',''.join(b))

for name,s in {'circle-dim':circle(False),'circle-lit':circle(True),'flash':flash(),'smoke':smoke()}.items():
    open(f'{OUT}/{name}.svg','w').write(s)
import gzip
for f in sorted(os.listdir(OUT)):
    d=open(f'{OUT}/{f}','rb').read(); print(f,len(d),len(gzip.compress(d,9)))
