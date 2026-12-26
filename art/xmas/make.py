#!/usr/bin/env python3
"""Writes web/art/xmas/**. Run from the repository root: python3 art/xmas/make.py"""
import gzip,os,re,sys,glob,importlib
sys.dont_write_bytecode=True
HERE=os.path.dirname(os.path.abspath(__file__)); ROOT=os.path.dirname(os.path.dirname(HERE)); sys.path.insert(0,HERE)
def view(island,place):
    f=f'{ROOT}/web/art/{island}/{place}-day.svg'
    if os.path.exists(f): return re.search(r'viewBox="([^"]+)"',open(f).read(600)).group(1)
    return '-225 -370 450 385'
def write(path,vb,body):
    os.makedirs(os.path.dirname(path),exist_ok=True)
    w,h=vb.split()[2:]
    data=f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{vb}" width="{w}" height="{h}">{body}</svg>\n'
    open(path,'w').write(data)
for f in sorted(glob.glob(HERE+'/place_*.py')):
    m=importlib.import_module(os.path.basename(f)[:-3])
    for place,body in m.PLACES.items(): write(f'{ROOT}/web/art/xmas/{m.ISLAND}/{place}.svg',view(m.ISLAND,place),''.join(body))
    for place,body in getattr(m,'GRID',{}).items(): write(f'{ROOT}/web/art/xmas/grid/{m.ISLAND}/{place}.svg','0 0 1200 1200',''.join(body))
import grid
for island,place,body,_ in grid.build(ROOT): write(f'{ROOT}/web/art/xmas/grid/{island}/{place}.svg','0 0 1200 1200',body)
total={}
for f in sorted(glob.glob(ROOT+'/web/art/xmas/**/*.svg',recursive=True)):
    z=len(gzip.compress(open(f,'rb').read(),9)); rel=os.path.relpath(f,ROOT+'/web/art/xmas'); k=os.path.dirname(rel); total[k]=total.get(k,0)+z
    if z>3000: print('TOO BIG',rel,z)
print(total)
