"""Apply the same one-pass code to stock and to the marker experiment."""
from pathlib import Path
import shutil,subprocess,sys
work=Path(sys.argv[1])
src=Path('src/regexp')
for side in ['single','marked','both']:
    out=work/side
    shutil.copytree(work/'stock',out,symlinks=True)
    patch=Path('onepass.patch' if side=='single' else 'candidate.patch').resolve()
    subprocess.run(['git','apply','--whitespace=error',patch],cwd=out,check=True)
def body(side):
    return (work/side/src/'exec.go').read_text()
start='type onePassMachine struct {'
end='// doMatch reports'
base=body('stock')
before=body('marked')
after=body('single')
assert base[base.index(start):base.index(end)]==before[before.index(start):before.index(end)]
assert before[:before.index('// A queue')]==after[:after.index('// A queue')]
combined=before[:before.index(start)]+after[after.index('// onePassPool holds'):after.index(end)]+before[before.index(end):]
(work/'both'/src/'exec.go').write_text(combined)
for side in ('stock','marked','both'):
    shutil.copyfile(work/'single'/src/'onepass_exec_test.go',work/side/src/'onepass_exec_test.go')
