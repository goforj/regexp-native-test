"""Fetch Go CL 354909 patch set 2 and adapt only the instruction pointer syntax."""
import base64,hashlib,shutil,subprocess,sys,time,urllib.request
from pathlib import Path
work=Path(sys.argv[1]).resolve()
rev='2c321dd5fa9491821a56c7496df7c70cb40f8262'
url='https://go-review.googlesource.com/changes/354909/revisions/'+rev+'/patch'
for i in range(3):
    try:
        patch=base64.b64decode(urllib.request.urlopen(url,timeout=30).read())
        break
    except OSError:
        if i==2:raise
        time.sleep(2**i)
h=hashlib.sha256(patch).hexdigest()
assert h=='ccbf34f453f134914e70a010ae97f01bc64b46d3d3df83cca8c22c89d247a01f',h
print('Go CL 354909/2',rev,h,flush=True)
for old,new,count in [(b'= re.onepass.Inst[pc]',b'= &re.onepass.Inst[pc]',2),
                      (b'var inst onePassInst',b'var inst *onePassInst',1)]:
    assert patch.count(old)==count
    patch=patch.replace(old,new)
for side,delta in [('prefix',patch),('single',Path('onepass.patch').read_bytes())]:
    out=work/side
    shutil.copytree(work/'stock',out,symlinks=True)
    subprocess.run(['git','apply','--whitespace=error','-'],input=delta,cwd=out,check=True)
src=Path('src/regexp')
for side in ('stock','prefix'):
    shutil.copyfile(work/'single'/src/'onepass_exec_test.go',work/side/src/'onepass_exec_test.go')
for side in ('stock','prefix','single'):
    digest=hashlib.sha256((work/side/src/'exec.go').read_bytes()).hexdigest()
    print('exec.go',side,digest,flush=True)
    assert digest=={
        'stock':'5b6b8516900648fdd657d7fc464b7c51bd358012fa632aa5e73a4daa9831df74',
        'prefix':'a74c564f123488b96ccb39d772805145459a2334b4b38eadc24b2d171af7af35',
        'single':'226b2f3d2b89cff902d9a1d7f5898ef15c9cb573604c794affb992a2dffb5520',
    }[side]
