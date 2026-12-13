"""Measure first-match boolean queries after validating each expected span."""
from pathlib import Path
import subprocess as sp,sys,hashlib,json
work,out=map(Path,sys.argv[1:3])
cases=[]
def add(name,pattern,prefix,hit='',suffix=''):
    lo=len(prefix.encode()) if hit else -1
    hi=lo+len(hit.encode()) if hit else -1
    cases.append((name,pattern,prefix+hit+suffix,lo,hi))
abc='abc|xyz|pqr'
names='Tom|Sawyer|Huckleberry|Finn'
prose='A fishing boat was moored beneath a stone bridge. The river rose again that night. '
add('tiny',abc,'','abc')
add('short-miss',abc,'!'*63)
add('threshold-miss',abc,'!'*64)
add('threshold-hit',abc,'!'*61,'xyz')
add('overlap',abc,'ab'*30,'abc','!'*192)
add('near-hit',names,'a ','Tom',prose*1024)
add('natural-miss',names,prose*1024)
add('natural-hit',names,prose*1024,'Huckleberry')
add('folded','(?i:'+names+')',prose*1024,'sAWyer')
add('mix-width',r'(?i:kss|xyz)','漢字'*8096,'Kſs')
add('three-byte','夏洛克|约翰华生','漢字'*8096,'夏洛克')
add('two-byte','(?i:Шерлок|парк)','весна '*6096,'ПАРК')
add('repeat','Huck[a-zA-Z]+|Saw[a-zA-Z]+',prose*2048,'Sawyer')
add('fixed-prefix',r'([A-Za-z]awyer|[A-Za-z]inn)\s',prose*1024,'Finn ')
add('prefix-window',r'.{0,2}(Tom|Sawyer|Huckleberry|Finn)',prose*1024,'xxFinn')
add('masked-collision',abc,'qbs'*4096,'xyz')
add('collisions-only',abc,'qrs'*4096)
add('dense-near',names,'Toa'*4096,'Finn')
add('dense-full',names,'Hucx'*4096,'Finn')
add('branches','aaa|bbb|ccc|ddd|eee|fff|ggg|hhh','abcde'*4096,'hhh')
add('first-lane',abc,'','xyz','!'*1048573)
add('last-lane',abc,'!'*1048573,'xyz')
add('large-miss',names,'!'*1048576)
add('literal-control','context[.]Context',prose*1024,'context.Context')
add('quoted-control',r'"[a-z]+"',prose*512,'"test"')
corpus=work/'cases'
corpus.mkdir()
patterns=[]
expected=[]
for i,(name,pattern,text,lo,hi) in enumerate(cases):
    data=text.encode()
    assert (lo,hi)==(-1,-1) or 0<=lo<=hi<=len(data),name
    (corpus/str(i)).write_bytes(data)
    patterns.append([name,pattern,len(data),lo,hi,hashlib.sha256(data).hexdigest()])
    expected.append([i,lo,hi])
(corpus/'patterns').write_text(''.join(p[1]+'\n' for p in patterns))
(out/'cases.json').write_text(json.dumps(patterns,indent=2)+'\n')
if len(sys.argv)>3:sys.exit(0)
engines=['stock','trial','probe','shuffle','rust','trial_string','probe_string','shuffle_string']
def run(side,mode):
    rows=[list(map(int,l.split())) for l in sp.check_output([work/(side.split('_')[0]+'.bool'),corpus,mode],text=True,timeout=180).splitlines()]
    assert len(rows)==len(cases)
    for i,row in enumerate(rows):
        assert row[:3]==expected[i],(side,cases[i][0],row,expected[i])
        if mode!='verify':assert row[3]>=80000000 and row[4]>0 and row[5]==(row[4] if row[1]>=0 else 0)
    return rows
with (out/'offsets.jsonl').open('w') as f:
    for side in engines[:5]:print(json.dumps([side,run(side,'verify')]),file=f,flush=True)
with (out/'measure.jsonl').open('w') as f:
    for i in range(8):
        for k in (0,1,7,2,6,3,5,4):
            side=engines[(i+k)%8]
            print(json.dumps([i,side,run(side,'string' if '_' in side else 'bytes')]),file=f,flush=True)
        print('vector round',i,flush=True)
