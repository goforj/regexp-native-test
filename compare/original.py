"""Install the pinned old interpreter as a test-only oracle."""
from pathlib import Path
import hashlib,re,sys
root=Path(sys.argv[1])/'src/regexp'
source=(root/'backtrack.go').read_bytes()
assert hashlib.sha256(source).hexdigest()=='ac5a1e4cf49b1c7f4372c0a7c2e8d156100c17d3a114fcf9539f55d223d06092'
s=source.decode()
# The stack entries and constants have identical definitions in both builds.
s=s[:s.index('// A job is')]+s[s.index('// bitState holds'):]
s=s[:s.index('// maxBitStateLen returns')]+s[s.index('// reset resets'):]
for name in ('bitState','bitStatePool','newBitState','freeBitState','tryBacktrack','backtrack'):
    s=re.sub(r'\b'+name+r'\b','stock'+name[0].upper()+name[1:],s)
(Path(sys.argv[2])/'src/regexp/stock_interpreter_test.go').write_text(s)
