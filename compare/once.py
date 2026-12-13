"""Balance the order and position of each binary over 12 paired rounds."""
import subprocess,sys
from pathlib import Path
work,out=map(Path,sys.argv[1:3])
cases=[('regexp','^Benchmark(Anchored.*|OnePass.*|NotOnePass.*|Find|FindString)$'),
       ('regexp','^BenchmarkMatch_onepass_regex$/^(1K|32K|1M)$'),
       ('once','^BenchmarkExecution$')]
sides=['stock','single','marked','both']
for i in range(12):
    order=[sides[(i+j)%4] for j in (0,1,3,2)]
    print('round',i,order,flush=True)
    for side in order:
        with (out/(side+'.txt')).open('a') as stream:
            print('round',i,file=stream)
            for suffix,pattern in cases:
                args=[work/(side+'.'+suffix),'-test.cpu=1','-test.run=^$','-test.bench='+pattern,'-test.benchtime=100ms','-test.benchmem']
                result=subprocess.run(args,text=True,stdout=subprocess.PIPE)
                stream.write(result.stdout)
                result.check_returncode()
