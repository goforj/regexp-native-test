"""Compare boolean searches after checking complete spans on every input."""
from pathlib import Path
import hashlib,json,subprocess as sp,sys
work,out=[Path(a).resolve() for a in sys.argv[1:3]]
corpus=work/'cases'
corpus.mkdir(exist_ok=True)
# Each label is retained, including expressions Go may not classify as one-pass.
cases=[
    ('uri-hit',r'^https://','https://example.org/jobs/123',8),
    ('uri-miss',r'^https://','http://example.org/jobs/123',-1),
    ('literal-exact',r'^Content-Type$','Content-Type',12),
    ('literal-near',r'^Content-Type$','Content-Typo',-1),
    ('http-method',r'^(GET|PUT|DELETE|POST)$','POST',4),
    ('status',r'^[1-5][0-9][0-9]$','204',3),
    ('timestamp',r'^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$','2026-09-03T11:35:06Z',20),
    ('semver',r'^v([0-9]+)\.([0-9]+)\.([0-9]+)$','v12.345.6',9),
    ('version-miss',r'^v([0-9]+)\.([0-9]+)\.([0-9]+)$','v12.345.x',-1),
    ('key-value',r'^([A-Z_]+)=([a-z0-9_-]+)$','BUILD_LABEL=linux-arm64',23),
    ('id',r'^[a-zA-Z_][a-zA-Z_0-9]*$','metrics_total_42',16),
    ('uuid',r'^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$','c0ffee12-abc0-4afe-9ab0-123456789abc',36),
    ('letter-name',r'^\pL+$','Αθήνα東京',None),
    ('fold',r'(?i)^content-length$','CONTENT-Length',14),
    ('empty',r'^.*$','',0),
    ('newline',r'^.*$','abc\ndef',-1),
    ('unicode-prefix',r'^東京.','東京市ニュース',9),
    ('path',r'^/v[0-9]+/jobs/[0-9]+$','/v1/jobs/12345',14),
    ('line-4k',r'^.*$','x'*4096,None),
    ('line-late-miss-4k',r'^.*$','x'*4095+'\n',-1),
    ('identifier-4k',r'^[a-zA-Z0-9_]+$','abc238_Z'*512,None),
    ('letters-6k',r'^\pL+$','Σß界'*900,None),
    ('prefix-body-64k',r'^data:.*$','data:'+'x'*65531,None),
    ('dotall-1m',r'(?s)\A.*\z',('abc\n'*262144),None),
    ('ascii-1m',r'^[A-Za-z0-9_]+$','abc238_Z'*131072,None),
    ('late-miss-1m',r'^[A-Za-z0-9_]+$','A'*1048575+'!',-1),
    ('multibyte-1m',r'^\pL+$','界'*349526,None),
]
summary=[]
for i,(name,expr,text,expected) in enumerate(cases):
    data=text.encode()
    if expected is None:expected=len(data)
    assert -1<=expected<=len(data),name
    (corpus/str(i)).write_bytes(data)
    summary.append([name,expr,len(data),expected,hashlib.sha256(data).hexdigest()])
assert len({c[0] for c in cases})==len(cases)
(corpus/'patterns').write_text(''.join(c[1]+'\n' for c in cases))
(out/'cases.json').write_text(json.dumps(summary,indent=2)+'\n')
engines=['stock','prefix','single','rust']
if len(sys.argv)>3:sys.exit(0)
def run(side,mode):
    raw=sp.check_output([work/(side+'.bool'),corpus,mode],text=True,timeout=180)
    values=[list(map(int,row.split())) for row in raw.splitlines()]
    assert len(values)==len(cases)
    for i,row in enumerate(values):
        assert row[:3]==[i,0 if summary[i][3]>=0 else -1,summary[i][3]],(side,summary[i],row)
        if mode=='time':
            assert row[3]>=80000000 and row[4]>0 and row[5]==(row[4] if summary[i][3]>=0 else 0)
    return values
with (out/'offsets.jsonl').open('w') as f:
    for side in engines:print(json.dumps([side,run(side,'verify')]),file=f,flush=True)
with (out/'measure.jsonl').open('w') as f:
    for i in range(8):
        for k in (0,1,3,2):
            side=engines[(i+k)%4]
            print(json.dumps([i,side,run(side,'time')]),file=f,flush=True)
        print('boolean round',i,flush=True)
