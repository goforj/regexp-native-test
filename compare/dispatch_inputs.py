"""Compare precompiled boolean searches and check the first span for each case."""
from pathlib import Path
import subprocess as sp,sys,hashlib,json
work,out=map(Path,sys.argv[1:3])
cases=[
    ('runs',r'a+b+','acbbaaabbdd',4,9),
    ('prefix-miss',r'a+b+','acddee',-1,-1),
    ('runs-capture',r'a(a+b+)b','acbbaaabbdd',4,9),
    ('alternation',r'.bc(d|e)*$','abcddddddeeeededd',0,17),
    ('no-capture',r'.bc(?:d|e)*$','abcddddddeeeededd',0,17),
    ('end-hit',r'(foo|bar)[0-9]+z$','foo123z',0,7),
    ('end-miss',r'(foo|bar)[0-9]+z$','bar123x',-1,-1),
    ('end-near',r'(foo|bar)[0-9]+z$','baz123z',-1,-1),
    ('line',r'(?m)REQ-[0-9]+Z$','REQ-123Z\n'+'row 12345\n'*3276,0,8),
    ('unicode',r'界(.|\n)','日界京',3,9),
    ('unicode-class',r'\pL+','Σß界!',0,7),
    ('fold',r'(?i)k[ſs]*','Kſs',0,6),
    ('empty',r'(a?)*?b','',-1,-1),
    ('empty-end',r'$', 'hello',5,5),
    ('class',r'[a-zA-Z_][a-zA-Z0-9_]*','...Host_1!',3,9),
    ('path',r'/(api|jobs)/[0-9]+','GET /jobs/123 HTTP/1.1',4,13),
    ('literal',r'context\.Context','ctx context.Context',4,19),
    ('optional',r'((ab)?a)*b','abaaab',0,6),
    ('retry',r'(a|aa)*bc','a'*512+'bx',-1,-1),
    ('nested',r'(?:a+|b+)+$','a'*2048+'!',-1,-1),
    ('late-prefix',r'name=[a-z]+','.'*4096+'name=go',4096,4103),
    ('dense-prefix',r'ab+c','ab'*1024+'c',2046,2049),
    ('dense-miss',r'ab+c','ab'*1024+'d',-1,-1),
    ('late-class',r'[a-z]+:[0-9]+','.'*4096+'a:123',4096,4101),
    ('word',r'\bGET\b','xGET GET?',5,8),
    ('greek-run',r'\p{Greek}+','Σβ'*1536,0,6144),
    ('unicode-miss',r'界(山|川)','界本'*512,-1,-1),
    ('line-miss',r'(?m)^type [A-Za-z]+ struct','var x = 0\n'*500,-1,-1),
    ('nested-short',r'(?:a+|b+)+$','aaabb!',-1,-1),
    ('nested-hit',r'(?:a+|b+)+$','a'*2048+'b',0,2049),
    ('nested-same-block',r'(?:a+|b+)+$','a'*2048+'o',-1,-1),
    ('nested-unicode',r'(?:a+|b+)+$','a'*2048+'界',-1,-1),
    ('mixed-miss',r'(?:[A-Z]+|[0-9]+)+$','A'*4096+'!',-1,-1),
    ('mixed-hit',r'(?:[A-Z]+|[0-9]+)+$','A'*4096+'9',0,4097),
    ('name-bad',r'(?:[a-z]+[0-9]+)+$','ab12'*1024+'.',-1,-1),
    ('name-good',r'(?:[a-z]+[0-9]+)+$','ab12'*1024,0,4096),
    ('multi-last',r'(?:[a-z]+|界)+$','a'*1024+'界',0,1027),
    ('nullable',r'(?:a+|b?)+$','a'*512+'!',513,513),
    ('multiline',r'(?m)a+$','a'*512+'\n!',0,512),
    ('large-fail',r'(?:a+|b+)+$','a'*1048575+'!',-1,-1),
    ('large-match',r'(?:a+|b+)+$','a'*1048576,0,1048576),
    ('mixed-set-late',r'(?:[A-F]+|[0-9]+)+$', '!'+'A1'*8192,1,16385),
    ('mixed-set-miss',r'(?:[A-F]+|[0-9]+)+$', 'A1'*8192+'G',-1,-1),
    ('accept-non-ascii',r'(?:界+|🍎)+$', 'x'+'界🍎'*1024,1,7169),
    ('reject-non-ascii',r'(?:界+|🍎)+$', '界🍎'*1024+'山',-1,-1),
    ('fold-at-end',r'(?i)(?:k+|s+)+$', '!'+'Kſ'*1024,1,5121),
    ('letters-end',r'\pL+$','!'+'Σβ'*2048,1,8193),
    ('numbers-end',r'(?:\pL+|\pN+)+$', '!'+'Σ1'*2048,1,6145),
    ('suffix-capture',r'((a+|b+)+)$','!'+'abba'*1024,1,4097),
    ('empty-suffix',r'(?:a+|b+)+$', '',-1,-1),
    ('short-hit',r'(?:a+|b+)+$', 'a',0,1),
    ('near-miss',r'(?:a+|b+)+$', 'ao',-1,-1),
    ('context-needed',r'\b(?:a+|b+)+$', 'zaaaa',-1,-1),
    ('longer-alternative',r'(?:a+|bc)+$', 'a'*1024+'c',-1,-1),
    ('nonexact-concat',r'(?:[A-Z]+[0-9]+)+$', 'A1'*256+'!',-1,-1),
    ('suffix-any',r'(?s).+$', 'abc\n'*4096,0,16384),
    ('suffix-line',r'.+$','x'*4096+'\n',-1,-1),
]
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
engines=['stock','early','candidate']
def run(side,mode):
    rows=[list(map(int,l.split())) for l in sp.check_output([work/(side+'.bool'),corpus,mode],text=True,timeout=180).splitlines()]
    assert len(rows)==len(cases)
    for i,row in enumerate(rows):
        assert row[:3]==expected[i],(side,cases[i][0],row,expected[i])
        if mode=='time':assert row[3]>=80000000 and row[4]>0 and row[5]==(row[4] if row[1]>=0 else 0)
    return rows
with (out/'offsets.jsonl').open('w') as f:
    for side in engines:print(json.dumps([side,run(side,'verify')]),file=f,flush=True)
with (out/'measure.jsonl').open('w') as f:
    from itertools import permutations
    for i,order in enumerate(permutations(engines)):
        for side in order:
            print(json.dumps([i,side,run(side,'time')]),file=f,flush=True)
        print('boolean round',i,flush=True)
