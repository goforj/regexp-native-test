"""Compare precompiled short searches, then count the allocations of every iterator."""
from pathlib import Path
from hashlib import sha256
import json,subprocess as sp,sys
work,out=map(Path,sys.argv[1:])
sides=['stock','move','sized','base','call','current','helper','merged']
cases=[]
for expr in [r'\w{10,}','abcdefghij','[a-z]{10,}','x','^$','a*','[A-Z]x(?:a|ab)+']:
    for data in [b'',b'abcdef',b'abcdefghij',b'Xxa'*96]:
        cases.append(('case-'+str(len(cases)),expr,data))
def run(side,i,mode):
    return sp.check_output([work/(side+'.warm'),work/(str(i)+'.input'),work/(str(i)+'.pattern'),mode],timeout=60)
inventory=[]
for i,(name,expr,data) in enumerate(cases):
    (work/(str(i)+'.input')).write_bytes(data)
    (work/(str(i)+'.pattern')).write_text(expr+'\n')
    spans=[run(side,i,'verify') for side in sides]
    assert len(set(spans))==1,name
    inventory.append([name,expr,len(data),sha256(data).hexdigest(),len(spans[0].splitlines()),sha256(spans[0]).hexdigest()])
(out/'inventory.json').write_text(json.dumps(inventory,indent=1)+'\n')
with (out/'times.jsonl').open('w') as f:
    for j in range(12):
        order=sides if j%2==0 else sides[::-1]
        k=(j//2)%len(order)
        for side in order[k:]+order[:k]:
            result=sp.check_output([work/(side+'.bench'),'-test.run=^$','-test.bench=^BenchmarkIterator$','-test.benchtime=40ms','-test.benchmem'],timeout=90)
            assert result.count(b'BenchmarkIterator/')==36 and b'PASS' in result
            (out/f'{side}.{j}.bench').write_bytes(result)
        for i,(name,*_) in enumerate(cases):
            k=(i+j//2)%len(order)
            for side in order[k:]+order[:k]:
                idx,n,size,ns,num=map(int,run(side,i,'time').split())
                assert idx==0 and n==inventory[i][4] and ns>=100000000 and num>0
                f.write(json.dumps([j,name,side,n,size,ns,num])+'\n')
        print('complete',j,flush=True)
        f.flush()
