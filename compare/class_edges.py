"""Additional controls for whole-fragment retries under dense and sparse distributions."""
cases=[]
for ci,(cls,letter) in enumerate([('[A-Z]',b'X'),('[a界]','界'.encode()),('[ΩΨ]','Ψ'.encode()),('[a�]',b'\xff')]):
    for j,w in enumerate([3,8,9,16,31,32,33,65]):
        lit=(b'abaabc'*12)[:w]
        hit=letter+lit
        bad=letter+lit[:w//2]+b'!'+lit[w//2+1:]
        for mode,data in [
            ('sparse',b'.'*1000+bad+b'.'*32000+hit),
            ('dense', (bad+b'_'+hit)*132),
            ('wrong', (b'!'+lit)*400+hit),
            ('trunc', (b'ab'+bad)*335+hit[:-1]),
            ('utf8',('日'.encode()+lit[0:2])*1320+hit),
            ('mixed',(bad+lit+b'!')*32+hit+b'_'*30892+bad+hit)]:
            cases.append((f'join-{ci}-{j}-{mode}',cls+lit.decode(),data))
assert len(cases)==len(set((e,b) for _,e,b in cases))==192
