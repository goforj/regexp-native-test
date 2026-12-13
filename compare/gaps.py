"""Check exact offsets on generated inputs with overlapping and ambiguous gaps."""
from pathlib import Path
import hashlib,json,os,sys,subprocess,tempfile
b,repo,out=[Path(x).resolve() for x in sys.argv[1:4]]
expr=Path('gaps.txt').read_text().splitlines()
cases=[
    ('logs',expr[0],('begin request 3528 end request 4321 end\n'*2000)),
    ('lazy',expr[1],('begin request 3528 end request 4321 end\n'*2000)),
    ('dotall',expr[2],('begin 界\nπ end\n'*5000)),
    ('padded',expr[3],('begin x\n  y\n z end\n'+'line\n'*5)*1000),
    ('ambiguous',expr[3],('begin x end end\n'+'line\n'*5)*1000),
    ('ambiguous-lazy',expr[4],('begin x end end\n'+'line\n'*5)*1000),
    ('separator',expr[5],('begin,,\nX\n,Y\nZ,,end\n'+'line\n'*5)*1000),
    ('overlap',expr[6],'a'*12000),
    ('dense',expr[7],'a'*200000),
    ('sparse',expr[8],('abc12xyz'+'x'*6000+'xyz123abc')*160),
    ('cross',expr[9],('xyz x\n y abc\n'+'line\n'*4)*1000),
    ('mixed',expr[10],('xyz x\n y abc\nabc xy xyz\n'+'line\n'*4)*1000),
    ('too-long',expr[3],('begin'+'x'*6100+'end\n')*12),
    ('many-starts',expr[3],('begin '*256+'\n'+'other\n'*6)*32),
    ('runs',expr[3],('begin\n\nend\n'+'line\n'*5)*1000),
    ('repeated-miss',expr[0],('begin '*20000)),
    ('common-prefix',expr[8],('abYxyzabY\n'*20000)),
    ('reverse-utf8',expr[14],('x'*1700+'qqqq'+'🥝'*5+'abcxyz')*140),
    ('third-arm',expr[15],('x'*1700+'qqqq33end')*140),
    ('dense-marker',expr[14],('abcxyzabcabcqqqq33abc')*4000),
    ('late-marker',expr[14],('xyz'*12000+'aabc')*4),
    ('early-marker',expr[14],('abc'*12000+'axyz')*4),
    ('many-endings',expr[16],('abc x xyz xyz y xyz\n'+'row\n'*20)*160),
    ('above-limit',expr[17],('abc x xyz xyz y xyz\n'+'row\n'*20)*160),
    ('inner-lazy',expr[18],('abc x xyz xyz y xyz\n'+'row\n'*5)*600),
    ('escaped',expr[19],('abc🙂xyz'+'a'*602)*300),
    ('rare-start',expr[20],('xyz'*3600+'abcxyz')*16),
    ('rare-end',expr[20],('abc'*3600+'xyz')*16),
    ('long-single',expr[3],('begin'+'x'*12000+'end\n'+'row\n'*5)*10),
    ('adjacent-miss-tail',expr[3],'beginendend'+'z'*131072),
    ('early-tail',expr[3],'beginend'+'z'*131072),
    ('long-adjacent',expr[3],('begin'+'Z'*4200+'end\n')*128),
    ('later-start',expr[3],('begin\n\nend'+'w'*5000+'begin end\n'+'row\n'*4)*20),
    ('line-limit',expr[3],('begin'+'line\n'*3+'end\n'+'line\n'*4)*1000),
    ('max-bound',r'abc(?:\s*.+\s*){0,128}xyz',('abc'+'p xyz q xyz\n'*130)*8),
    ('unicode-lazy',expr[18],('abc 界 🌐 abc xyz xyz\n'+'row\n'*6)*300),
    ('lazy-lines',expr[4],('begin x end\nend\n'+'row\n'*5)*400),
    ('empty-lazy',expr[4],('beginendend'+'w'*1024)*80),
    ('sparse-overlap',expr[6],'a'*20+'X'*131072+'aa\n'),
    ('padded-chunks',expr[3],('begin'+' '*5000+'end\n'+'row\n'*5)*64),
    ('alternating',expr[9],('abc'+'x'*5000+'xyz\n'+'row\n'*3)*24),
]
names=['stock','trial','probe','rust']
os.environ['GOMAXPROCS']='1'
with tempfile.TemporaryDirectory(dir=b) as tmp:
    d=Path(tmp)
    def run(i,e,mode):
        pattern=d/(str(i)+('.rs' if e=='rust' else '.go'))
        return subprocess.check_output([b/(e+'.warm'),d/str(i),pattern,mode],timeout=180)
    checks=[]
    for i,(name,g,text) in enumerate(cases):
        data=text.encode()
        (d/str(i)).write_bytes(data)
        r=g.replace(r'[\s\S]',r'(?s:.)')
        for atom in ['w','s','b']:r=r.replace('\\'+atom,'(?-u:\\'+atom+')')
        assert g==g.strip() and '\n' not in g
        (d/(str(i)+'.go')).write_text(g+'\n')
        (d/(str(i)+'.rs')).write_text(r+'\n')
        spans=[run(i,e,'verify') for e in names]
        assert len(set(spans))==1,(name,[len(x) for x in spans])
        width=sum(int(y)-int(x) for _,x,y in (line.split() for line in spans[0].splitlines()))
        count=len(spans[0].splitlines())
        checks.append([name,g,r,len(data),hashlib.sha256(data).hexdigest(),count,width,hashlib.sha256(spans[0]).hexdigest()])
        print(i,name,len(data),count,width,flush=True)
    (out/'cases.json').write_text(json.dumps(checks,indent=2)+'\n')
    if len(sys.argv)>4:sys.exit(0)
    with (out/'measure.jsonl').open('w') as log:
        for i,c in enumerate(cases):
            for j in range(8):
                a=(i+j)%4
                for step in (0,1,3,2):
                    e=names[(a+step)%4]
                    v=list(map(int,run(i,e,'time').split()))
                    assert v[:3]==[0,*checks[i][5:7]] and v[3]>=45000000 and v[4]>0
                    print(json.dumps([i,j,e,v]),file=log,flush=True)
            if (i+1)%5==0:print('completed',i+1,flush=True)
