"""New deterministic cases covering changes in the frequent byte mid-search."""
from random import Random
rng=Random(0x430912a)
cases=[]
for ix,expr in enumerate(['ab','aaaaab','baaaabaa','1119111','streetcar','bluegreen','xyxyzxyzxy','ÉtÉ','KßK','文字列','0000000000000001','abcdefghijklmnopqrstuvwxy','011101','MIX9','xyxz','qmmmmmmmmm']):
    lit=expr.encode()
    for j in range(8):
        gap=rng.choice([1,4,15,31,65,99,128,249,281,512])
        chunks=[]
        for i in range(rng.randrange(15,68)):
            k=rng.randrange(1,len(lit))
            chunks.append(lit[:k]+b'!'+lit[k+1:]+b'-'*rng.randrange(0,gap+1))
        if j<4:unit=lit[j%len(lit):j%len(lit)+1]
        elif j==4:unit=b'@'
        elif j==5:unit=lit[1:]+lit[:1]+b'\xff'
        elif j==6:unit=b'\xe2\x82\xff'+lit[1:]
        else:unit=lit[:1]+b'!'+lit[2:]
        fill=rng.randrange(32760,110000)
        tail=(unit*(1+fill//len(unit)))[:fill]
        if j&1:tail+=b'_'+lit
        if j==2:tail+=b'_'+lit+lit+b'\xff'
        cases.append((f'change-{ix}-{j}',expr,b''.join(chunks)+tail))
assert len(cases)==len({(e,b) for k,e,b in cases})==128
