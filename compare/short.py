"""Run each Go build in every position with balanced adjacent pairs."""
from pathlib import Path
import subprocess as sp,sys
work,out=map(Path,sys.argv[1:])
cases=[('regexp','^Benchmark(Find.*|Literal|NotLiteral|NotOnePass.*|ReplaceAll|OnePassShortA|MatchClass.*)$'),
       ('test','^BenchmarkEndings$')]
sides=['stock','single','trial','probe']
for i in range(12):
    order=[sides[(i+k)%4] for k in (0,1,3,2)]
    print('round',i,order,flush=True)
    for side in order:
        with (out/(side+'.txt')).open('a') as log:
            print('round',i,file=log,flush=True)
            for suffix,pattern in cases:
                sp.run([work/(side+'.'+suffix),'-test.run=^$','-test.cpu=1','-test.bench='+pattern,'-test.benchtime=100ms','-test.benchmem'],stdout=log,check=True)
