export const LOOK = ['haze', 'mid', 'zen', 'amb0', 'amb1', 'fill', 'sun', 'rim', 'deep', 'teal', 'shal', 'crest', 'foam', 'cloud', 'cloudLow', 'grade', 'warm', 'light'];
// k: glow, lamps, how much it is evening, saturation. m: halo, cloud shadow, vignette, night
const STEP = 'float sstep(float a, float b, float x){ float t = clamp((x - a)/(b - a), 0., 1.); return t*t*(3. - 2.*t); }\n';
const HEAD = `#version 300 es
precision highp float; precision highp int; precision highp sampler2D; precision highp sampler2DShadow;
uniform float uT; uniform vec3 uEye, ${LOOK.map((n) => 'c_' + n).join(', ')}; uniform vec4 uK, uM2, uHaze; uniform sampler2D uN;
${STEP}float nz(vec2 p){ return texture(uN, p).r; } float nz2(vec2 p){ return texture(uN, p + .37).g; }
vec3 finish(vec3 c, float d){ c = mix(c, c_haze*.92, clamp(1. - exp(-max(0., d - uHaze.x)*uHaze.y), 0., 1.)); c *= c_grade; c = clamp((c*(2.51*c+.03))/(c*(2.43*c+.59)+.14), 0., 1.); c = pow(c, vec3(1./2.2)); float l = dot(c, vec3(.3,.59,.11)); c = clamp(mix(vec3(l), c, uK.w), 0., 1.); c = mix(c, c*c*(3.-2.*c), .34); vec2 v = gl_FragCoord.xy/uHaze.zw - .5; return c*(1. - uM2.z*sstep(.35, .95, length(v))); }
float cloudShade(vec2 p){ return 1. - uM2.y*sstep(.52, .66, nz(p*.0021 + vec2(uT*.0014, uT*.0006))); }
`;
const SHADE = `uniform sampler2DShadow uSh, uShN; uniform mat4 uL0, uL1;
float shadowAt(vec3 P, vec3 N){ vec3 q = (uL1*vec4(P + N*.10, 1.)).xyz*.5 + .5; vec2 e = min(q.xy, 1. - q.xy); float in1 = sstep(.0, .06, min(e.x, e.y));
  float a = 1.; if(in1 > 0.){ a = 0.; for(int i=0;i<4;i++){ vec2 o = (vec2(i&1, i>>1) - .5)*1.3/2048.; a += texture(uShN, vec3(q.xy + o, q.z - .0012)); } a *= .25; } if(in1 >= 1.) return a;
  vec3 s = (uL0*vec4(P + N*.5, 1.)).xyz*.5 + .5; float b = 0.; if(min(min(s.x, s.y), min(1.-s.x, 1.-s.y)) < 0.) b = 1.; else { for(int i=0;i<4;i++){ vec2 o = (vec2(i&1, i>>1) - .5)*1.3/2048.; b += texture(uSh, vec3(s.xy + o, s.z - .0022)); } vec2 r = min(s.xy, 1. - s.xy); b = mix(1., b*.25, sstep(.0, .03, min(r.x, r.y))); } return mix(b, a, in1); }
vec3 shade(vec3 alb, vec3 N, vec3 P, float sh, vec3 lamp){ vec3 V = normalize(uEye - P); if(dot(N, V) < 0.) N = -N; float nl = dot(N, c_light), up = N.y*.5 + .5; vec3 amb = mix(c_amb0, c_amb1, up) + lamp*uK.y; vec3 fill = c_fill*max(dot(N, normalize(vec3(-.45,.35,1.))), 0.); float cs = cloudShade(P.xz); vec3 sun = c_sun*sstep(-.04, .42, nl)*sh*cs; float rim = pow(1. - max(dot(N, V), 0.), 3.)*(.35 + .65*sh)*sstep(-.5, .4, nl); return alb*(amb + fill + sun) + c_rim*rim*(.10 + alb*.5); }
`;
export const WORLD_VS = `#version 300 es
precision highp float; layout(location=0) in vec3 aP; layout(location=1) in vec4 aN; layout(location=2) in vec4 aC; layout(location=3) in vec4 aL;
uniform mat4 uVP, uM; uniform float uT; uniform vec4 uFlat; out vec3 wP, wN, vC, vL; out float vM;
void main(){ vec3 p = aP; float s = aN.w; if(s > 0.){ float w = sin(uT*3.4 + p.x*.35 + p.z*.21 - s*2.6)*s; p.z += w*.9; p.y += w*.28; } vec4 q = uM*vec4(p, 1.); wN = mat3(uM)*aN.xyz; vC = aC.rgb*aC.rgb; vM = floor(aC.a*255. + .5); vL = aL.rgb*aL.rgb*4.;
  if(uFlat.w > 0.){ float t = max(q.y - uFlat.w, 0.)/uFlat.y; q.xyz -= vec3(uFlat.x, 0., uFlat.z)*t; q.y = uFlat.w; } wP = q.xyz; gl_Position = uVP*q; }`;
export const WORLD_FS = HEAD + SHADE + `in vec3 wP, wN, vC, vL; in float vM; uniform float uA; out vec4 o;
void main(){ float d = distance(wP, uEye); vec3 N = normalize(wN), c;
  if(vM > 0. && vM < 100.5) c = vC*(1.1 + 3.4*(vM/100.))*uK.x;
  else { c = shade(vC, N, wP, shadowAt(wP, N), vL); if(vM > 254.) c += vC*vec3(1.5,.78,.42)*uK.z*.55*mix(1.15, .35, sstep(12., 88., wP.y)); else if(vM > 100.5) c += vC*(1.1 + 3.4*(vM - 100.)/100.)*uK.x*uK.z*.8; }
  o = vec4(finish(c, d), uA); }`;
export const DEPTH_FS = `#version 300 es
precision mediump float; out vec4 o; void main(){ o = vec4(1.); }`;
export const DARK_FS = `#version 300 es
precision mediump float; uniform vec4 uDark; out vec4 o; void main(){ o = uDark; }`;
export const GROUND_VS = `#version 300 es
precision highp float; layout(location=0) in vec3 aP; layout(location=1) in vec4 aN; layout(location=2) in vec2 aG; layout(location=3) in vec4 aL; uniform mat4 uVP; out vec3 wP, wN, vL; out float vR; flat out float vI;
void main(){ wP = aP; wN = aN.xyz; vR = aG.x; vI = aG.y; vL = aL.rgb*aL.rgb*4.; gl_Position = uVP*vec4(aP, 1.); }`;
export const GROUND_FS = HEAD + SHADE + `in vec3 wP, wN, vL; in float vR; flat in float vI; uniform sampler2D uPaint; uniform vec4 uWorld; out vec4 o;
float stones(vec2 q, out float v){ q.x += .5*step(1., mod(q.y, 2.)); vec2 t = fract(q); v = fract(sin(dot(floor(q), vec2(12.99,78.23)))*437.5); return sstep(.0,.07,t.x)*sstep(1.,.93,t.x)*sstep(.0,.07,t.y)*sstep(1.,.93,t.y); }
void main(){ float d = distance(wP, uEye); vec2 p = wP.xz; vec3 N = normalize(wN), alb; vec4 pt = texture(uPaint, (p - uWorld.xy)/uWorld.zw); float e = (pt.r*255. - 128.)/14. + (nz(p*.11) - .5)*.9, on = sstep(-.12, .12, e), id = vI, rho = vR + (nz(p*.021) - .5)*.09, close = 1. - sstep(90., 320., d);
  vec3 sand = vec3(1.,.74,.42), wet = vec3(.62,.42,.28); alb = mix(wet, sand, sstep(.05,.55,wP.y))*(1. - .10*close*step(.62, nz(p*.9))); float slope = sstep(.80,.60,N.y), g = sstep(.815,.805,rho); vec3 path = mix(vec3(1.,.80,.55), vec3(.93,.68,.48), step(.5, nz2(p*.05))); float v, gap;
  if(id > 5.5 && id < 6.5){ float s = nz(p*.05)*.6 + nz2(p*.16)*.4; alb = mix(vec3(.50,.61,.86), vec3(.74,.83,.98), sstep(.34,.62,s)); alb = mix(vec3(.38,.68,.86), alb, sstep(.1,.9,wP.y)); alb = mix(alb, vec3(.60,.70,.92), slope*.5); alb += .05*close*step(.7, nz2(p*1.3)); path = vec3(.46,.55,.80)*(1. - .16*close*sstep(.55,.62,nz(p*.55))); }
  else { vec3 grass = mix(vec3(.135,.50,.27), vec3(.27,.64,.31), sstep(.45,.55, nz(p*.012 + .4)*.7 + nz2(p*.05)*.3)); grass *= 1. + close*.22*(nz(p*vec2(.62,.9)) - .5) + close*.12*step(.64, nz2(p*vec2(1.7,.55))); grass = mix(vec3(.075,.36,.25), grass, sstep(.805,.775,rho)); alb = mix(alb, grass, g); alb = mix(alb, vec3(.33,.22,.38), sstep(.70,.50,N.y)*g*.8);
    gap = stones(p*vec2(.40,.46), v); path = mix(vec3(.80,.60,.44), mix(vec3(.93,.72,.52), vec3(1.,.84,.62), v), mix(.8, gap, close)); }
  if(id > 6.5 && id < 11.5){ gap = stones(p*.27, v); vec3 st = mix(vec3(.50,.42,.55), mix(vec3(.72,.60,.62), vec3(.86,.70,.62), v), gap); alb = mix(alb, st, sstep(.74,.71,rho)); on = 0.; }
  alb = mix(alb, mix(alb*.62, path, sstep(.0,.55,e)), on*sstep(1.02,.9,vR));
  if(id < .5){ vec2 q = p - vec2(0.,31.); float r = length(q); if(r < 19.){ float a = atan(q.x, q.y), k = sstep(.0,.10, sin(a*8. + r*.35)); vec3 pl = mix(vec3(1.,.86,.66), vec3(.92,.50,.52), k*sstep(8.4,8.7,r)*sstep(17.1,16.8,r)); pl *= 1. - .13*close*(1. - sstep(.0,.10, abs(fract(r*.42) - .5)*2.)); pl = mix(pl, vec3(.42,.28,.62), sstep(17.6,17.8,r)); alb = pl; } }
  float sh = shadowAt(wP, N); alb *= mix(1., pt.g, .9); vec3 c = shade(alb*mix(1., .5, uM2.w), N, wP, mix(sh, .5 + .3*sh, uM2.w), vL*mix(1., .55, uM2.w)) + alb*vec3(1.,.60,.27)*pt.b*uK.z*1.05; o = vec4(finish(c, d), 1.); }`;
export const SEA_VS = `#version 300 es
precision highp float; layout(location=0) in vec3 aP; uniform mat4 uVP; out vec3 wP; void main(){ wP = aP; gl_Position = uVP*vec4(aP, 1.); }`;
export const SEA_FS = HEAD + SHADE + `in vec3 wP; uniform sampler2D uShore; uniform vec4 uWorld; out vec4 o;
void main(){ vec2 p = wP.xz; vec3 V = uEye - wP; float d = length(V); V /= d; vec2 uv = (p - uWorld.xy)/uWorld.zw; vec2 cl = clamp(uv, 0., 1.); float ds = texture(uShore, cl).r + length((uv - cl)*uWorld.zw);
  float near = 1. - sstep(120., 520., d); vec4 a = texture(uN, p*.0105 + vec2(uT*.0035, uT*.0052)), b = texture(uN, p*.031 + vec2(-uT*.009, uT*.011)), e = texture(uN, p*.092 + vec2(uT*.024, uT*.016)); float h = a.r*2.3 + b.r*.95 + e.r*.34;
  vec2 s = ((a.ba - .5)*.35 + (b.ba - .5)*.55 + (e.ba - .5)*(.35 + .5*near))*1.0; vec3 N = normalize(vec3(-s.x, 1., -s.y)); float f = .03 + .97*pow(1. - max(dot(V, N), 0.), 4.2); vec3 R = reflect(-V, N); R.y = abs(R.y);
  vec3 body = mix(c_deep, c_teal, sstep(.9, 2.5, h)*.60 + .24); body = mix(body, c_shal, .88*exp(-max(ds, 0.)*.085)); body *= .82 + .36*(e.r*.5 + b.r*.5); float sh = shadowAt(wP, vec3(0.,1.,0.))*cloudShade(p); body *= .70 + .42*sh;
  vec3 c = mix(body, mix(c_haze, c_mid, sstep(.05, .55, R.y)), f*.75); float gl = max(dot(R, c_light), 0.); c += c_sun*(pow(gl, 38.)*.22 + pow(gl, 260.)*2.2*sstep(.40, .62, e.g))*sh;
  // Two directions and three scales that never line up, or the tiles of the noise show from above.
  vec2 r1 = mat2(.93, .37, -.37, .93)*p, r2 = mat2(.64, -.77, .77, .64)*p; float crest = sstep(.60, .74, nz(r1*vec2(.0137,.043) + vec2(uT*.004, -uT*.012))*.62 + nz2(r2*vec2(.021,.034) + vec2(-uT*.006, uT*.004))*.38)*sstep(.44, .66, nz2(r2*.0031 + .2))*(1. - sstep(380., 900., d)); c += c_crest*crest*.10;
  float fo = ds + 1.6*(nz(p*.06 + vec2(uT*.004, 0.)) - .5) + .5*sin(uT*1.1), foam = sstep(1.9, .9, fo)*step(-3., ds); for(int k=0;k<3;k++){ float r = mod(float(k)*4.2 - uT*1.15, 12.6); foam += sstep(.62,.15, abs(fo - (13.2 - r)))*(r/12.6)*sstep(.42,.58, nz(p*.045 + float(k)*.2))*.6; }
  c = mix(c, c_foam*(.55 + .6*sh), clamp(foam, 0., 1.)*.84); o = vec4(finish(c, d), 1.); }`;
export const SKY_VS = `#version 300 es
out vec2 vUv; void main(){ vec2 p = vec2((gl_VertexID<<1)&2, gl_VertexID&2); vUv = p*2.-1.; gl_Position = vec4(p*2.-1., .99999, 1.); }`;
export const SKY_FS = HEAD + `in vec2 vUv; uniform vec3 uR, uU, uF; out vec4 o; void main(){ vec3 r = normalize(uF + uR*vUv.x + uU*vUv.y); float y = max(r.y, 0.); vec3 c = mix(c_haze, c_mid, sstep(0., .2, y)); c = mix(c, c_zen, sstep(.12, .62, y)); float an = atan(r.x, -r.z)/3.14159265, w = textureLod(uN, vec2(an, y*1.1) + vec2(uT*.0004, 0.), 0.).r + .4*(textureLod(uN, vec2(an*4., y*4.) + .37, 0.).g - .5); c = mix(c, mix(c_cloudLow, c_cloud, clamp(.3 + y*5., 0., 1.)), sstep(.50,.60, w - y*.6)*sstep(.0,.05,y)*.8); c += c_sun*pow(max(dot(r, c_light), 0.), 60.)*.4; if(uM2.w > .3){ vec2 q = floor(r.xz/(y + .3)*160.); float h = fract(sin(dot(q, vec2(12.99,78.23)))*43758.5); c += step(.996, h)*sstep(.04,.2,y)*.8*sstep(.3, 1., uM2.w); } o = vec4(finish(c, 0.), 1.); }`;
export const CARD_VS = `#version 300 es
precision highp float; layout(location=0) in vec3 aP; layout(location=1) in vec4 aN; layout(location=2) in vec2 aUV; layout(location=3) in vec4 aL; uniform mat4 uVP; out vec3 wP, wN, vL; out vec2 vUv; void main(){ wP = aP; wN = aN.xyz; vUv = aUV; vL = aL.rgb*aL.rgb*4.; gl_Position = uVP*vec4(aP, 1.); }`;
export const CARD_FS = HEAD + SHADE + `in vec3 wP, wN, vL; in vec2 vUv; uniform float uA; uniform sampler2D uAtlas; out vec4 o; void main(){ vec4 t = texture(uAtlas, vUv); if(t.a < .5) discard; float d = distance(wP, uEye); vec3 s = t.rgb/max(t.a, .001), alb = pow(s, vec3(2.2)), N = normalize(wN); float w = sstep(.95,.985,s.r)*sstep(.84,.89,s.g)*sstep(.72,.62,s.b)*sstep(.45,.52,s.b); vec3 c = shade(alb, N, wP, mix(1., shadowAt(wP, N), .8), vL) + alb*(.06 + .5*uK.z*uK.y); c = mix(c, c_warm, w); o = vec4(finish(c, d), uA); }`;
export const FOLK_VS = `#version 300 es
precision highp float; layout(location=0) in vec3 aP; layout(location=1) in vec3 aN; layout(location=2) in vec3 aC; layout(location=3) in vec4 aK; layout(location=4) in vec2 aUV;
layout(location=5) in vec4 i0; layout(location=6) in vec4 i1; layout(location=7) in vec4 i2; layout(location=8) in vec4 i3; layout(location=9) in vec4 i4; layout(location=10) in vec4 i5;
// The colours of its look: skin, hair, bottom, legs, hands; i4 has that of the top.
layout(location=11) in vec4 i6; layout(location=12) in vec4 i7; layout(location=13) in vec4 i8; layout(location=14) in vec4 i9;
uniform mat4 uVP; uniform vec4 uFlat, uHaze, uM2; uniform float uUnit; uniform vec3 uEye; uniform vec2 uInk; out vec3 wP, wN, vC, vL; out vec2 vUv; flat out vec2 vF; flat out float vS, vArt;
void rx(inout vec3 p, inout vec3 n, float a, vec3 o){ float c = cos(a), s = sin(a); p -= o; p.yz = vec2(p.y*c - p.z*s, p.y*s + p.z*c); n.yz = vec2(n.y*c - n.z*s, n.y*s + n.z*c); p += o; }
void rz(inout vec3 p, inout vec3 n, float a, vec3 o){ float c = cos(a), s = sin(a); p -= o; p.xy = vec2(p.x*c - p.y*s, p.x*s + p.y*c); n.xy = vec2(n.x*c - n.y*s, n.x*s + n.y*c); p += o; }
void ry(inout vec3 p, inout vec3 n, float a){ float c = cos(a), s = sin(a); p.xz = vec2(p.x*c + p.z*s, -p.x*s + p.z*c); n.xz = vec2(n.x*c + n.z*s, -n.x*s + n.z*c); }
void main(){ vec3 p = aP, n = aN; int part = int(aK.x + .5); float w = aK.y; if(w > .5 && abs(w - i4.w) > .4 && abs(w - i5.w) > .4){ p = vec3(0., 60., 0.); n = vec3(0.); }
  if(part == 1){ rx(p, n, i3.y, vec3(0.,150.,0.)); ry(p, n, i3.x); } else if(part == 2) rx(p, n, i1.y, vec3(-21.,52.,0.)); else if(part == 3) rx(p, n, i1.z, vec3(21.,52.,0.));
  else if(part == 4){ rz(p, n, -i2.z, vec3(-46.,122.,0.)); rx(p, n, i2.x, vec3(0.,122.,0.)); } else if(part == 5){ rz(p, n, i2.w, vec3(46.,122.,0.)); rx(p, n, i2.y, vec3(0.,122.,0.)); }
  rx(p, n, i3.z, vec3(0.)); p.y += i1.w; ry(p, n, i0.w); wP = p*uUnit*i1.x + i0.xyz; wN = n; int slot = int(aK.z*.5 + .01); vec3 own = slot == 0 ? i4.rgb : slot == 1 ? i6.rgb : slot == 2 ? vec3(i6.a, i7.rg) : slot == 3 ? vec3(i7.ba, i8.r) : slot == 4 ? i8.gba : i9.rgb; vC = max(aC*mix(vec3(1.), mix(own, vec3(1.), (i9.a > .5 ? .02 : .14)*uM2.w*(1. - smoothstep(.18, .34, dot(own, vec3(.3,.59,.11))))), aK.z - 2.*float(slot)), vec3(0.)); vL = vec3(1.,.72,.42)*i5.y; vS = i5.x; vArt = i9.a; vUv = aUV; vF = vec2(aK.w, i3.w);
  if(uFlat.w > 0.){ float g = i0.y + .07, t = max(wP.y - g, 0.)/uFlat.y; wP -= vec3(uFlat.x, 0., uFlat.z)*t; wP.y = g; } gl_Position = uVP*vec4(wP, 1.);
  // Outline: the same figure a little wider, seen from the inside. It lies slightly further back, so that arms get no line across the body.
  if(uInk.x > 0.){ vec4 q = gl_Position, a = uVP*vec4(wP + wN*.05, 1.), b = uVP*vec4(wP + normalize(wP - uEye)*.35, 1.); vec2 s = (a.xy/a.w - q.xy/q.w)*uHaze.zw; float w = clamp(uInk.y*.16/distance(i0.xyz, uEye), 1.3, 2.)*uInk.x; q.xy += s/max(length(s), 1e-4)*w*2./uHaze.zw*q.w; q.z = b.z/b.w*q.w; gl_Position = q; } }`;
export const FOLK_FS = HEAD + SHADE + `in vec3 wP, wN, vC, vL; in vec2 vUv; flat in vec2 vF; flat in float vS, vArt; uniform vec2 uInk; out vec4 o;
// Whoever has a look keeps the colours of the 2D art: the light falls on a grey surface, and its brightness and tint are put on them. finish() alone turns skin red in the shade.
const float GREY = .55, LIT = .76;
// By day the shade is lighter and hardly blue, or pale skin looks grey in it.
vec3 toned(vec3 l){ float day = 1. - max(uK.z, uM2.w), g = dot(l, vec3(.3,.59,.11)); return mix(l, vec3(mix(g, 1., .7)), .9*day); }
float seg(vec2 p, vec2 a, vec2 b){ vec2 q = p - a, l = b - a; return length(q - l*clamp(dot(q,l)/dot(l,l), 0., 1.)); }
void main(){ if(uInk.x > 0.){ o = vec4(mix(vec3(.09,.05,.22), vec3(.50,.46,.80), uM2.w), 1.); return; } float d = distance(wP, uEye); bool art = vArt > .5 && vF.x < .5; vec3 al = art ? vec3(GREY) : vC, N = normalize(wN), c = shade(al, N, wP, mix(1., shadowAt(wP + vec3(0.,1.2,0.), N), .75), vL) + al*(.18*uK.z + .10*uM2.w);
  if(vF.x > .5){ float mood = floor(vF.y), seed = fract(vF.y), t = uT + seed*40.; vec2 q = vec2(abs(vUv.x), vUv.y - 9.); float aa = max(fwidth(vUv.x), .4), ey = 0., shine = 0.; int face = int(vArt + .5) - 1, eyes = face < 0 ? 0 : face % 8, mouth = face < 0 ? -1 : face/8; vec3 gold = vec3(1.,.58,.12)*1.25;
    if(mood == 1.){ ey = sstep(aa, -aa, abs(length(q - vec2(24.,-7.)) - 13.) - 3.6)*step(-7., q.y); } else if(mood == 2.){ ey = sstep(aa, -aa, abs(length(q - vec2(24.,6.)) - 13.) - 2.8)*step(q.y, 2.); } else if(eyes == 3) ey = sstep(aa, -aa, abs(length(q - vec2(24.,-7.)) - 13.) - 3.6)*step(-7., q.y); else { float bl = step(.965, fract(t*.31)), ry = mix(eyes == 1 ? 16. : eyes == 4 ? 9. : 13., 2., bl); ey = sstep(1. + aa*.12, 1. - aa*.12, length((q - vec2(24., 0.))/vec2(eyes == 1 ? 12. : eyes == 4 ? 11. : 8.5, ry)));
      if(eyes == 2){ ey = max(ey*step(q.y, 1.), sstep(aa, -aa, seg(q, vec2(12.,2.), vec2(37.,-1.)) - 2.2)); } else if(eyes == 4) ey = max(ey, sstep(aa, -aa, seg(q, vec2(32.,4.), vec2(40.,10.)) - 2.)); else if(eyes == 5) ey = max(ey, sstep(aa, -aa, min(seg(q, vec2(30.,8.), vec2(36.,16.)), seg(q, vec2(32.,3.), vec2(40.,8.))) - 1.7)); else if(eyes == 1 && bl < .5) shine = sstep(aa, -aa, length(vec2(vUv.x - 24.*sign(vUv.x), q.y) - vec2(-4.,6.)) - 4.2); }
    c = mix(mix(c, gold, ey), vec3(1.6), shine); if(mood == 2.) c *= .55; vec3 cream = vec3(1.,.90,.70);
    if(mood == 3.){ float m = 3. + 7.*abs(sin(t*8.)); vec2 r = abs(vUv - vec2(0.,-24.)) - vec2(10., m*.6); c = mix(c, cream, sstep(aa, -aa, length(max(r, 0.)) - 3.)); } else if(mouth >= 0){ vec2 l = vUv - vec2(0.,-24.); float a = mouth == 1 ? max(length(l - vec2(0.,6.)) - 15., l.y - 6.) : mouth == 2 ? seg(l, vec2(-9.,0.), vec2(9.,0.)) - 2.2 : mouth == 5 ? (length(l/vec2(.75,1.)) - 9.) : max(abs(length(l - vec2(0.,mouth == 3 ? 6. : 9.)) - (mouth == 3 ? 8. : 13.)) - 2.2, l.y - 3.), pink = mouth == 1 ? max(length(l - vec2(0.,-10.)) - 8., a + 2.) : mouth == 4 ? max(length((l - vec2(6.,-6.))/vec2(1.,1.3)) - 6., l.y + 4.) : mouth == 3 ? length((vec2(abs(vUv.x) - 47., vUv.y + 9.))/vec2(1.5,1.)) - 6. : 9.;
      float dim = mood == 2. ? .4 : 1.; c = mix(c, cream, sstep(aa, -aa, a)*dim); c = mix(c, vec3(1.,.28,.34), sstep(aa, -aa, pink)*dim); }
    else { vec2 l = vUv - vec2(0.,-26.); float a = min(min(seg(l, vec2(-14.,-9.), vec2(-7.,9.)), seg(l, vec2(-7.,9.), vec2(0.,-9.))), min(seg(l, vec2(-11.,-3.), vec2(-3.,-3.)), min(seg(l, vec2(10.,-9.), vec2(10.,9.)), 99.))); c = mix(c, cream, sstep(aa, -aa, a - 2.)*(mood == 2. ? .4 : 1.)); } }
  c = finish(c, d); if(art) c = min(pow(vC, vec3(1./2.2))*toned(c/LIT), 1.); o = vec4(c, vS); }`;
export const DOT_VS = `#version 300 es
precision highp float; layout(location=0) in vec4 aP; layout(location=1) in vec3 aS; uniform mat4 uVP; uniform vec3 uEye; uniform float uT, uPx; uniform vec4 uK; out vec4 vC; flat out float vS;
${STEP}void main(){ vec3 p = aP.xyz; float s = aS.x, k = aP.w, z = aS.y, a = 1.; vec3 c = vec3(.95,.97,1.); if(k < .5){ float t = fract(uT*.75 + s), an = s*150.; p += vec3(cos(an)*t*4.4*(.4 + .6*fract(s*17.)), 6.2*t - 9.2*t*t, sin(an)*t*4.4*(.4 + .6*fract(s*17.))); c = vec3(.86,1.,.97); a = .9; }
  else if(k < 1.5){ float t = fract(s + uT*(.045 + .02*fract(s*31.))); p.y = 62. - t*60.; p.x += sin(uT*.6 + s*60.)*3. + uT*0.; p.z += cos(uT*.5 + s*90.)*3.; a = sstep(0.,.1,t)*sstep(1.,.93,t); }
  else if(k < 2.5){ float t = fract(s + uT*.07); p += vec3(t*t*9. + sin(t*9. + s*6.)*.8, t*19., -t*3.); z *= .55 + 1.7*t; a = .62*sstep(0.,.1,t)*(1. - sstep(.45,1.,t)); c = vec3(.92,.90,.97); }
  else if(k > 4.5){ float t = fract(s + uT*.035); p += vec3(sin(t*11. + s*20.)*1.7 + t*5., t*30., cos(t*9. + s*31.)*1.7); a = sstep(0.,.06,t)*sstep(1.,.9,t); c = fract(s*37.) < .5 ? vec3(1.,.62,.55) : vec3(.50,.76,1.); }
  else if(k > 3.5){ float t = fract(s + uT*.06); p += vec3(t*t*4.5 + sin(t*8. + s*6.)*.8, t*9., -t*1.6); z *= .6 + 1.5*t; a = .46*sstep(0.,.18,t)*(1. - sstep(.4,1.,t)); c = vec3(.97,.97,1.); }
  else { float t = fract(s + uT*.9); p += vec3(sin(s*50. + uT*2.)*.6*(1.-t), t*4.6, cos(s*70. + uT*1.7)*.6*(1.-t)); z *= 1.2 - t; c = mix(vec3(1.,.85,.35), vec3(1.,.35,.12), t); a = 1. - t; }
  if(k > .5 && k < 2.6 || k > 4.5) c *= mix(1., .55, uK.z); else if(k > 3.5) c *= mix(vec3(1.), vec3(.74,.86,1.), uK.z); vS = k; gl_Position = uVP*vec4(p, 1.); gl_PointSize = clamp(z*uPx/gl_Position.w, 1.2, 220.); vC = vec4(c, a*(k > .5 && k < 1.5 ? min(1., .35 + z*uPx/gl_Position.w*.4) : 1.)); }`;
export const DOT_FS = `#version 300 es
precision mediump float; in vec4 vC; flat in float vS; out vec4 o; ${STEP}void main(){ float r = length(gl_PointCoord*2. - 1.); if(vS > 4.5){ float shine = sstep(.26, .12, length((gl_PointCoord - vec2(.33,.30))*vec2(1.,1.35)*2.)), rim = sstep(.55, .97, r), a = vC.a*sstep(1., .94, r)*(.14 + .62*rim + .8*shine); if(a < .01) discard; a = min(a, 1.); o = vec4(mix(vC.rgb, vec3(1.), max(shine, .35*rim))*a, a); return; }
  float a = vC.a*(vS > 1.5 ? sstep(1., .1, r) : sstep(1., .6, r)); if(a < .01) discard; o = vec4(vC.rgb*a, a); }`;
/** The marks of happen.ts. */
export const MARK_VS = `#version 300 es
precision highp float; layout(location=0) in vec4 aA; layout(location=1) in vec4 aB; layout(location=2) in vec4 aC; layout(location=3) in float aO; uniform mat4 uVP; uniform vec3 uR, uU, uEye; uniform float uPx; out vec2 vQ; out vec4 vC; flat out float vK, vO;
void main(){ vec2 q = vec2(gl_VertexID&1, gl_VertexID>>1)*2.-1.; vK = aB.w; vO = aO; vC = aC; vQ = q; vec3 p = aA.xyz; float z = max((uVP*vec4(aB.w > 2.5 ? aA.xyz : aB.xyz, 1.)).w, .1), least = .7*z/uPx, w = max(aA.w, least); if(aB.w < 1.5) vC.a *= mix(1., clamp(aA.w/least, .35, 1.), step(aA.w, least));
  if(aB.w > 2.5) p += aB.xyz*q.x*aA.w + vec3(0., (q.y*.5 + .5)*aA.w, 0.);
  else if(aB.w > .5 && aB.w < 1.5){ vec3 d = aB.xyz - aA.xyz; d = length(d) > 1e-4 ? normalize(d) : uU; vec3 side = cross(d, uEye - aB.xyz); side = length(side) > 1e-4 ? normalize(side) : uR; p = (q.y > 0. ? aB.xyz : aA.xyz) + side*q.x*w*(q.y > 0. ? 1. : .35); }
  else p += (uR*q.x + uU*q.y)*w;
  gl_Position = uVP*vec4(p, 1.); }`;
export const MARK_FS = `#version 300 es
precision highp float; in vec2 vQ; in vec4 vC; flat in float vK, vO; out vec4 o; ${STEP}void main(){ vec3 c = vC.rgb; float a = vC.a;
  if(vK > 2.5){ float r = length(vec2(vQ.x, vQ.y*.5 + .5)), t = (1. - r)/.028; if(t < 0. || t > 6.) discard; int i = int(t); c = i == 0 ? vec3(1.,.56,.56) : i == 1 ? vec3(1.,.76,.48) : i == 2 ? vec3(1.,.94,.63) : i == 3 ? vec3(.65,.93,.71) : i == 4 ? vec3(.59,.82,1.) : vec3(.79,.71,1.); a *= sstep(0., .7, t)*sstep(6., 5.3, t)*sstep(0., .12, vQ.y*.5 + .5); }
  else if(vK > 1.5){ float r = length(vQ); if(r > 1.) discard; a *= exp(-r*r*3.2)*(1. - r*r); }
  else if(vK > .5) a *= (vQ.y*.5 + .5)*sstep(1., .5, abs(vQ.x));
  else a *= sstep(1., .6, length(vQ));
  if(a < .004) discard; o = vec4(c*a, a*vO); }`;
export const HALO_VS = `#version 300 es
precision highp float; layout(location=0) in vec3 aP; layout(location=1) in vec4 aC; layout(location=2) in vec2 aR; uniform mat4 uVP; uniform vec3 uR, uU, uF; uniform float uT; uniform vec4 uM2; out vec2 vQ; out vec3 vC;
void main(){ vec2 q = vec2(gl_VertexID&1, gl_VertexID>>1)*2.-1.; float tw = aR.y > 0. ? .72 + .28*sin(uT*3.1 + aR.y*1.9) : 1.; vC = uM2.x*aC.rgb*aC.a*tw; vQ = q; vec3 p = aP + (uR*q.x + uU*q.y)*aR.x - uF*aR.x*.35; gl_Position = uVP*vec4(p, 1.); }`;
export const HALO_FS = `#version 300 es
precision mediump float; in vec2 vQ; in vec3 vC; out vec4 o; void main(){ float r = length(vQ); if(r > 1.) discard; float a = (exp(-r*r*5.)*.30 + exp(-r*r*60.)*.55)*(1. - r); o = vec4(vC*a, 0.); }`;
export const WAKE_VS = `#version 300 es
precision highp float; uniform mat4 uVP; uniform vec4 uBoat; out vec2 vL; out vec2 vW; void main(){ vec2 q = vec2(gl_VertexID&1, gl_VertexID>>1); vL = vec2(-9. + q.x*62., (q.y*2. - 1.)*18.); float c = cos(uBoat.z), s = sin(uBoat.z); vec2 l = vec2(-vL.x, vL.y)*1.2; vW = uBoat.xy + vec2(l.x*s + l.y*c, l.x*c - l.y*s); gl_Position = uVP*vec4(vW.x, .12, vW.y, 1.); }`;
export const WAKE_FS = HEAD + `in vec2 vL, vW; uniform vec4 uBoat; out vec4 o; void main(){ float b = vL.x + 6., y = abs(vL.y), tr = clamp(1. - b/58., 0., 1.); if(b < 0.) discard; float w = 1.4 + b*.25, n = nz(vW*.12), a = sstep(.5 + b*.03, 0., abs(y - w))*tr*tr*(.4 + .9*n) + sstep(w*.7, 0., y)*tr*tr*tr*.55*sstep(.38,.6,n); a = clamp(a*uBoat.w, 0., 1.)*.85; o = vec4(finish(c_foam*.95, 0.)*a, a); }`;
export const DISC_VS = `#version 300 es
precision highp float; layout(location=0) in vec3 aP; layout(location=1) in vec3 aN; layout(location=2) in vec4 iP; uniform mat4 uVP; out vec3 wP, wN; out float vS; void main(){ float a = iP.w*3.14159265, c = cos(a), s = sin(a); vec3 p = vec3(aP.x, aP.y*c - aP.z*s, aP.y*s + aP.z*c), n = vec3(aN.x, aN.y*c - aN.z*s, aN.y*s + aN.z*c); vS = aP.y; wP = p + iP.xyz; wN = n; gl_Position = uVP*vec4(wP, 1.); }`;
export const DISC_FS = HEAD + SHADE + `in vec3 wP, wN; in float vS; out vec4 o; void main(){ vec3 alb = vS > 0. ? vec3(.032,.024,.09) : vec3(1.,.94,.82); o = vec4(finish(shade(alb, normalize(wN), wP, 1., vec3(uK.y*2.)), distance(wP, uEye)), 1.); }`;
/** A soft patch below whoever stands or sits, so that nobody seems to float where the sun does not reach. */
export const FOOT_VS = `#version 300 es
precision highp float; layout(location=0) in vec4 aI; uniform mat4 uVP; out vec2 vQ; void main(){ vQ = vec2(float(gl_VertexID & 1), float(gl_VertexID >> 1))*2. - 1.; gl_Position = uVP*vec4(aI.x + vQ.x*aI.w, aI.y, aI.z + vQ.y*aI.w, 1.); }`;
export const FOOT_FS = `#version 300 es
precision mediump float; in vec2 vQ; out vec4 o; void main(){ float a = 1. - length(vQ); if(a <= 0.) discard; o = vec4(0., 0., 0., a*a*(3. - 2.*a)*.5); }`;
