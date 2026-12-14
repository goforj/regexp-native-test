"""Extra inputs spanning both edges of the new word coverage and changes in density."""
from random import Random
rng=Random(0x71b5aa)
cases=[]
for width in [7,8,9,10,11,12,13,16,21,32]:
    lit=bytes(rng.choice(b"abccde") for _ in range(width))
    def miss(i):
        return lit[:i]+b'!'+lit[i+1:]
    first=miss(width-1)+miss(2)+miss(1)
    middle=miss(width//2)
    for label,body in [
        ('same',middle*6100),('before',miss(1)*5100+lit),('after',miss(width-2)*5300+lit),
        ('overlap',(middle+lit)*1700),('gap',b'_'*8192+middle*5200+lit),
        ('random',b''.join(miss(rng.randrange(width))+b'-'*rng.randrange(7) for _ in range(4500))),
        ('late',b'_'*9000+lit+b'_'*152000),('early',lit+b'_'*184000),
        ('mixed',b''.join(first+lit+b'-'*rng.randrange(8,120) for _ in range(240))+b'$'*135000)]:
        cases.append((f'confirm-{width}-{label}',lit.decode(),first+body))
assert len({(e,b) for k,e,b in cases})==len(cases)==90
