"""Compare frequent, absent, ambiguous and long suffixes with the same spans."""
import sys,subprocess as sp,json,hashlib
from pathlib import Path
work,out=map(Path,sys.argv[1:3])
cases=[
    ('request-start',r'(?m)REQ-[0-9]+Z$', 'REQ-123Z\n'+'row 12345\n'*3276),
    ('request-miss',r'(?m)REQ-[0-9]+Z$', 'row 12345\n'*3276),
    ('request-dense',r'(?m)REQ-[0-9]+Z$', 'REQ-123Z\n'*512),
    ('request-early',r'(?m)REQ-[0-9]+Z$', 'REQ-12X\n'*256+'REQ-1Z\n'),
    ('query',r'id=[0-9]+', 'item?a=1&id=76354&section=test\n'*4096),
    ('word',r'version [0-9]+\.[0-9]+', 'status ok version 11.12\n'*512),
    ('optional',r'logs?(?:/[^/ ]+)?','log/a logs/b log '*512),
    ('overlapping',r'aa[bc]', 'aaaab aac '*512),
    ('control-literal','abc','abc '*512),
    ('control-class','[a-z]+','abc def '*512),
    ('control-anchored','^abc[0-9]+$', 'abc123'),
    ('control-short','ab.+', 'abc'),
    ('unicode',r'ab\p{Greek}+', '行 abαβγ 123 '*2048),
    ('fold',r'ab(?i:k|s)', 'abK abſ abc '*512),
    ('end-hit',r'status:[0-9]+Z$', 'pending '*8192+'status:123Z'),
    ('end-miss',r'status:[0-9]+Z$', 'pending '*8192+'status:123X'),
    ('single-long-run',r'ab[0-9]+X','ab'+'1'*8192+'X'),
    ('long-suffix',r'ab[0-9]{200}X',('ab'+'1'*200+'X')*64),
    ('nested',r'ab(?:[a-z]+)*X', 'ab'+'a'*2048),
    ('lazy',r'ab.*?Q','abhelloQ right '*1024),
    ('miss-1MiB',r'ab[A-Z]+Q','field=1 '*131072),
    ('late-1MiB',r'ab[A-Z]+Q','field=1 '*131072+'abABCQ'),
    ('dense-fail',r'aa[bc]', 'a'*65536),
    ('ambiguous',r'ab(?:a|aa)*X','ab'+'a'*2048),
    ('word-boundary',r'(?m)^func [a-z]+', 'func name() {\n}\n'*4096),
]
terms='author|build|cache|debug|error|field|group|header|index|join|key|load|merge|node|output|parser|query'.split('|')
sample='the quick brown fox ran past the station and then went home. '*1024
for n in [8,9,12,16,17]:
    cases.append(('alternatives-'+str(n),'|'.join(terms[:n]),sample+terms[n-1]))
cases.extend([
    ('short-alternatives','|'.join(terms[:12]),sample[:1024]),
    ('dense-alternatives','|'.join(terms[:12]),' '.join(terms[:12])*256),
    ('folded-alternatives','(?i:'+'|'.join(terms[:12])+')',sample+'KEY'),
    ('shared-bit-miss','abc|def|ghi|jkl|mno|pqr|stu|vwx|yzA','azc'*4096),
    ('shared-bit-hit','abc|def|ghi|jkl|mno|pqr|stu|vwx|yzA','azc'*4096+'yzA'),
    ('multiple-widths','KſK|界文字|ghi|jkl|mno|pqr|stu|vwx|yzA','世界文書'*4096+'界文字'),
    ('query-mixed','id=[a-zA-Z_0-9]+;', 'id=ab_cd73; missing value '*2048),
    ('query-miss','id=[a-zA-Z_0-9]+;', 'id=; no match '*2048),
    ('long-mixed','id=[a-zA-Z_0-9]+;', 'id='+'abc123_'*1024+';'),
    ('int-count','id=[0-9]{2,5}[0-9]', 'id=123456 '*1024),
    ('binary-range',r'ab[\x00-\x1f]{3,}!', 'ab\x00\x01\x1f!'*512),
])
hard='ABCD|CDEF|EFGH|GHIJ|IJKL|KLMN|MNOP|OPQR|QRST|STUV|UVWX|WXYZ'
alpha='abcdefghijklmnopqrstuvwxyz'
cases.extend([
    ('hard-1MiB',hard,'a'*1048576),
    ('hard-dense',hard,'ABCDEFGHIJKLMNOPQRSTUVWXY'*1024),
    ('wordlist-1MiB','|'.join(terms[:12]),(sample*17)[:1048576]+'load'),
    ('many-26','|'.join(x+'TAG' for x in alpha),sample+'zTAG'),
    ('many-52','|'.join(x+'OK' for x in alpha+alpha.upper()),sample+'zOK'),
    ('overlapping','abcde|bcx|cxj|def|ghi|jkl|mno|pqr|stu','abcxj'*2048),
    ('punctuation','ABC|DEF|GHI|JKL|MNO|PQR|STU|VWX|!a!|:b:|@c@','AzZ!a!:b:@c@'*1024),
    ('duplicate','|'.join(terms)+'|address',sample+'address'),
    ('same-first','|'.join('prefix'+x for x in terms),sample+'prefixload'),
    ('last-partial','|'.join(terms),sample+'quer'),
])
rest='|def|ghi|jkl|mno|pqr|stu|vwx|yzA|Bcd'
dup='|'.join(terms)+'|address'
cases.extend([
    ('duplicate-1MiB',dup,(sample*17)[:1048576]+'address'),
    ('duplicate-miss',dup,sample),
    ('duplicate-dense',dup,'address author '*1024),
    ('duplicate-partial',dup,'addresX authoX '*1024),
    ('short-first','abc|abcdef'+rest,'abcdef-'*2048),
    ('long-first','abcdef|abc'+rest,'abcdef-'*2048),
    ('separated','abcdef'+rest+'|abc','abcdef-abcX'*1024),
    ('factored','abcd|abcefg'+rest,'abcefg-abcd-abcX'*1024),
    ('keywords','break|case|const|continue|default|else|func|for|goto|import|map|package|range|return|select|struct|type|var','const continue return func case struct '*512),
    ('over-capacity','abc(?:de|fg){6}'+rest,'abcde'*2048),
])
fold='(?i:break|case|const|continue|default|else|func|for|goto|import|map|package|range|return|select|struct|type|var)'
special='(?i:key|keys|ask|ark|sky|skid|mask|aks|kss|sss|kks|!k!|stu|value|end)'
cases.extend([
    ('fold-1MiB',fold,'the quick brown fox '*52429+'ReTURN'),
    ('fold-miss',fold,'the quick brown fox '*2048),
    ('fold-dense',fold,'CONST Continue ReTURN func caſe ſtruct '*512),
    ('fold-width',special,'ſKy maſK ſſſ KKſ Keyſ aſK '*512),
    ('fold-prefix',special,'KEYSkeys sKID skY! '*1024),
    ('fold-partial',special,'Kez ſKx ſſX KŦſ ẞ Σ '*1024),
    ('captured-end','.bc(d|e)*$', 'abcddddddeeeededd'),
    ('capture-dense','(a|ab)(b*)','abbb ax '*1024),
    ('capture-empty','(?:()|a)*b','aaab baab '*512),
    ('capture-overlap','((a?)*)*b','aaaaX'*128+'b'),
])
mixed='KſK|界文字|ghi|jkl|mno|pqr|stu|vwx|yzA'
cities='東京|香港|京都|上海|重庆|大阪|台北|深圳|北京|名古屋|広島'
icons='😃a|😄b|😅c|😆a|😇b|😀c|😎a|🙃b|🙈c|🌍a|🌙b'
tail='|abc|def|ghi|jkl|mno|pqr|stu|vwx|yzA'
cases.extend([
    ('utf8-ascii',mixed,'read this short excerpt from a book. '*32768),
    ('utf8-miss',mixed,'文書資料，語言文字。'*8192),
    ('utf8-rare',mixed,'文書資料，語言文字。'*8192+'界文字'),
    ('utf8-dense',mixed,'KſKghi界文字jkl'*2048),
    ('utf8-short',mixed,'世界文書界文字'),
    ('utf8-prefix','界|界文字'+tail,'世界文字'*4096),
    ('utf8-long','界文字|界'+tail,'世界文字'*4096),
    ('utf8-two','éx|ßy'+tail,'ézüssáçéy ßz '*4096+'ßy'),
    ('utf8-inner','ab界|éx'+tail,'ab思ab草abc abb '*4096),
    ('utf8-cities',cities,'京都大阪 東京 香港，大阪と東京 '*2048),
    ('utf8-cities-miss',cities,'東北都市'*8192),
    ('utf8-four',icons,'🌊🙉🙈c😏😆a🌍a💡 '*2048),
    ('utf8-fold','(?i:Σxy)'+tail,'σXY Σxy '*2048),
    ('utf8-replacement','a�b'+tail,'axb a�b '*1024),
    ('utf8-too-large','界'*75+tail,'界'*64+'yzA'),
])
sides=['stock','single','trial','probe','rust']
manifest=[]
for i,(name,expr,text) in enumerate(cases):
    blob=text.encode()
    manifest.append([name,expr,len(blob),hashlib.sha256(blob).hexdigest()])
    (work/f'pattern{i}').write_text(expr+'\n')
    (work/f'input{i}').write_bytes(blob)
(out/'cases.json').write_text(json.dumps(manifest,indent=2)+'\n')
if len(sys.argv)>3:sys.exit(0)
def run(i,engine,mode):
    return sp.check_output([work/(engine+'.warm'),work/f'input{i}',work/f'pattern{i}',mode],timeout=90)
with (out/'offsets.jsonl').open('w') as f, (out/'measure.jsonl').open('w') as m:
    for i,(name,expr,text) in enumerate(cases):
        ref=None
        for side in sides:
            raw=run(i,side,'verify')
            if ref is None:ref=raw
            assert ref==raw,(name,side,len(raw),len(ref))
            spans=[list(map(int,line.split())) for line in raw.splitlines()]
            count=len(spans)
            width=sum(hi-lo for _,lo,hi in spans)
            print(json.dumps([i,side,count,width,hashlib.sha256(raw).hexdigest()]),file=f,flush=True)
        for j in range(5):
            for k in [0,1,4,2,3]:
                side=sides[(j+k)%5]
                v=list(map(int,run(i,side,'time').split()))
                assert v[:3]==[0,count,width] and v[3]>=100000000 and v[4]>0
                print(json.dumps([i,j,side,v]),file=m,flush=True)
        print('checked',name,flush=True)
