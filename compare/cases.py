from pathlib import Path
from hashlib import sha256
import sys,subprocess as sp,json
work,out=map(Path,sys.argv[1:3])
book=(work/'rebar/benchmarks/haystacks/sherlock.txt').read_bytes()
assert sha256(book).hexdigest()=='242ec73a70f0a03dcbe007e32038e7deeaee004aaec9a09a07fa322743440fa8'
cases=[
('negated','[a-q][^u-z]{13}x',book),
('english','[^a-z]{3}the',book),
('identifier','[a-z][a-z]{3}ing',book),
('missing','[^x]{8}XYZZY',book),
('rare','[^ ]{4}Holmes',book),
('dense','[^z]{3}x',b'abax'*4096),
('overlap','[a-q][^!]{80}x',b'x'*4096),
('overlap-late','[a-q][^!]{80}x',b'x'*4096+b'a'+b'x'*81),
('unicode','[界語]{2}ab',('界語abZ語界xy'*1024).encode()),
('malformed','[^0-9]{2}abc',b'\xff\x80abc\x00'*2048),
('tiny','[^0-9]{2}abc',b'**abc'),
('variable-control','[^x]{1,4}abc',b'x!xyababc'*800),
('future-control','[ab][bc]{2,4}xyz',b'abcxyz'*800),
('ascii-control','[a-z]shing',book),
]
cases.extend([
('middle','[b-s][^!]{8}x',b'x'*4096+b'c'+b'x'*9+b'x'*4096),
('shared','[a-q][^!]{6}a',b'a'*4096),
('near','[ab][^0-9]{15}x',b'axx0xxxxxxxxxax'*256),
('greedy','[ab]+xyz',b'xyz'*1024+b'aaxyz'),
('negated-ascii','[^!][^!]{15}xx',b'xxxxx!'*1024),
])
assert len(cases)==19
cases.extend([
    ('short-absent','[^z]{3}x',b'doge'),
    ('short-present','[a-q][^u-z]{13}x',b'axxxxxxxxxxxxxx'),
    ('shared-failure','[a-q][^!]{5}x',b'xxx!xxx'*2048),
    ('late-negated','[^1]{3,32}xy',b'1xy'*4096+b'aaaaxy'),
    ('range-word','[^a-z]{1,4}the',book),
    ('overlapping-run','[ab][bc]+xyz',b'b'*256+b'xyz'+b'cbxyz'*256),
    ('greedy-overlap','[^z]{1,10}xx',b'x'*16384),
    ('non-ascii','[^語]{2,4}界','日世界語界界界'.encode()*2048),
    ('too-few','[ab][bc]{2,4}xyz',b'bbxyz'*1024),
    ('many-candidates','[ab][^y]{42}x',b'cxxx'*10240+b'ax'+b'x'*42),
    ('literal','Holmes',book),
    ('unrelated','[a-z]+ing',book),
])
def run(side,i,mode):
    return sp.check_output([work/(side+'.warm'),work/(str(i)+'.input'),work/(str(i)+'.pattern'),mode],timeout=60)
inventory=[]
variants=['stock','candidate','revised','rust']
for i,(name,expr,data) in enumerate(cases):
    (work/(str(i)+'.input')).write_bytes(data)
    (work/(str(i)+'.pattern')).write_text(expr+'\n')
    sides=variants[:3] if name=='malformed' else variants
    spans=[run(s,i,'verify') for s in sides]
    assert len(set(spans))==1,name
    total=len(spans[0].splitlines())
    inventory.append([name,expr,len(data),sha256(data).hexdigest(),total,sha256(spans[0]).hexdigest()])
(out/'inventory.json').write_text(json.dumps(inventory,indent=1)+'\n')
with (out/'times.jsonl').open('w') as f:
    for j in range(12):
        for i,(name,*_) in enumerate(cases):
            sides=variants[:3] if name=='malformed' else variants
            order=sides[::-1] if (j//len(sides))%2 else sides
            k=(i+j)%len(order)
            for side in order[k:]+order[:k]:
                idx,n,size,ns,num=map(int,run(side,i,'time').split())
                assert idx==0 and n==inventory[i][4] and ns>=50000000 and num>0
                f.write(json.dumps([j,name,side,n,size,ns,num])+'\n')
        print('complete',j,flush=True)
        f.flush()
