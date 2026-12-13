"""Extract three assembly controls from the two standalone regexp patches."""
from pathlib import Path
import shutil,sys,subprocess
root=Path(__file__).resolve().parent
work=Path(sys.argv[1]).resolve()
work.mkdir()
asm='src/regexp/starts_block_amd64.s'
for name in ['blocks','vex']:
    subprocess.run(['git','apply','--whitespace=error','--include='+asm,root/(name+'.patch')],cwd=work,check=True)
    if name=='blocks':old=(work/asm).read_text()
    else:new=(work/asm).read_text()
assert old.count('MOVD AX, X4')==1 and old.replace('MOVD AX, X4','VMOVD AX, X4')==new
setup='\tMOVL $15, AX\n\tMOVD AX, X4\n'
point='\tVBROADCASTI128 (SI), Y0'
assert setup in old and point in old
early=old.replace(setup,'').replace(point,setup+point)
for name,src in [('legacy',old),('vector',new),('early',early)]:
    body=src[src.index('TEXT ·startBytes'):]
    body=body.replace('·startBytes','·'+name).replace('startBody<>',name+'Body<>')
    (work/(name+'_amd64.s')).write_text(src.split('//go:build')[0]+'#include "textflag.h"\n\n'+body)
shutil.copyfile(root/'moves.go',work/'moves.go')
