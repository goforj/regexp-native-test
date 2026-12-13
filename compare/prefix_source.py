"""Measure independent searches over a fixed set of Go source files."""
from pathlib import Path
import hashlib,json,os,sys,subprocess,tempfile
b,repo,out=[Path(x).resolve() for x in sys.argv[1:4]]
stock=b/'stock'
assert subprocess.check_output(['git','-C',stock,'rev-parse','HEAD'],text=True).strip()=='8b66a5f5102d116d51deb9fcf0619e908ec192ac'
paths=[p for p in sorted((stock/'src/net/http').glob('*.go')) if not p.name.endswith('_test.go')]
extra=os.environ.get('GOSRC')=='1'
if extra:
    paths=[p for p in sorted((stock/'src/go').rglob('*.go')) if not p.name.endswith('_test.go') and 'testdata' not in p.parts]
source=b'\n'.join(p.read_bytes() for p in paths)
source.decode('utf-8')
(out/'files.txt').write_text(''.join((p.relative_to(stock).as_posix() if extra else p.name)+'\n' for p in paths))
cases=[
    ('declarations',r'(?m)^func (?:\([^)\n]+\) )?([a-zA-Z_][a-zA-Z_0-9]*)\('),
    ('identifiers',r'\b[a-zA-Z_][a-zA-Z_0-9]*\b'),
    ('types',r'(?m)^type ([A-Za-z0-9_]+) (struct|interface)'),
    ('returns',r'\breturn\b'),
    ('conditions',r'if .* != nil \{'),
    ('comments',r'(?m)^[ \t]*//[^\n]*'),
    ('markers',r'\b(TODO|FIXME|BUG)\b'),
    ('decimal',r'\b[0-9]{2,5}\b'),
    ('references',r'(?i:rfc)[ \t]*([0-9]+)'),
    ('urls',r'https?://[^\x09\x0A\x0D "<>]+'),
    ('imports',r'"[a-z]+(?:/[a-z0-9]+)+"'),
    ('status',r'\bStatus[A-Za-z]+\b'),
    ('context',r'context\.Context'),
    ('missing',r'package_that_does_not_exist'),
    ('errors',r'(?:errors\.New|fmt\.Errorf)\('),
    ('methods',r'\b(GET|POST|PATCH|PUT|DELETE|HEAD|OPTIONS)\b'),
    ('keywords','break|case|default|else|for|goto|import|map|package|range|select|type|var'),
    ('headers','Accept|Cache-Control|Date|ETag|Host|Location|Origin|Referer|Server|User-Agent|Vary'),
    ('types-list','bool|complex64|error|float64|int32|string|uint64|Writer|Reader|Handler|Client'),
    ('methods-list','Append|Close|Dial|Error|Flush|Get|Hijack|Listen|New|Parse|Read|Serve|Write'),
    ('reports','alert|broken|corrupt|denied|exception|failed|invalid|missing|panic|rejected|timeout|unknown|warning'),
    ('repeated-start','break|case|const|continue|default|else|func|for|goto|import|map|package|range|return|select|struct|type|var'),
    ('more-headers', 'Accept|Authorization|Cache-Control|Content-Type|Date|ETag|Host|Location|Origin|Referer|Server|User-Agent|Vary'),
    ('more-methods', 'Append|Close|Dial|Error|Flush|Get|Hijack|Listen|New|Parse|ReadFull|Read|ServeHTTP|Serve|WriteString|Write'),
    ('more-types', 'bool|complex64|complex128|error|float32|float64|int32|int64|string|uint32|uint64|Writer|Reader|Handler|Client'),
    ('short-first', 'Read|ReadFull|Write|WriteString|Append|Close|Dial|Error|Flush|Get|Hijack|Listen|New|Parse|Serve|ServeHTTP'),
    ('diagnostics', 'assert|assign|break|check|convert|continue|declaration|error|invalid|lookup|missing|panic|recover|return|unknown|unreachable'),
    ('folded-list', '(?i:break|case|const|continue|default|else|func|for|goto|import|map|package|range|return|select|struct|type|var)'),
    ('fold-headers', '(?i:Accept|Authorization|Cache-Control|Content-Type|Date|ETag|Host|Location|Origin|Referer|Server|User-Agent|Vary)'),
    ('fold-methods', '(?i:Append|Close|Dial|Error|Flush|Get|Hijack|Listen|New|Parse|ReadFull|Read|ServeHTTP|Serve|WriteString|Write)'),
    ('fold-diagnostics', '(?i:assert|assign|break|check|convert|continue|declaration|error|invalid|lookup|missing|panic|recover|return|unknown|unreachable)'),
]
if extra:cases=cases[16:]
names=['stock','single','trial','probe','rust']
os.environ['GOMAXPROCS']='1'
with tempfile.TemporaryDirectory(dir=b) as tmp:
    d=Path(tmp)
    def run(i,e,mode):
        pattern=d/(str(i)+('.rs' if e=='rust' else '.go'))
        return subprocess.check_output([b/(e+'.warm'),d/str(i),pattern,mode],timeout=180)
    checks=[]
    for i,(name,g) in enumerate(cases):
        data=source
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
            for j in range(5):
                a=(i+j)%5
                for e in names[a:]+names[:a]:
                    v=list(map(int,run(i,e,'time').split()))
                    assert v[:3]==[0,*checks[i][5:7]] and v[3]>=100000000 and v[4]>0
                    print(json.dumps([i,j,e,v]),file=log,flush=True)
            if (i+1)%5==0:print('completed',i+1,flush=True)
