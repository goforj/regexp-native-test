use regex::bytes::Regex;
use std::{env, fs, hint::black_box, path::Path, time::Instant};

fn main() -> Result<(),Box<dyn std::error::Error>> {
    let args:Vec<String>=env::args().collect();
    let dir=Path::new(&args[1]);
    for (id,expr) in fs::read_to_string(dir.join("patterns"))?.lines().enumerate(){
        let re=Regex::new(expr)?;
        let text=fs::read(dir.join(id.to_string()))?;
        let (lo,hi)=re.find(&text).map(|m|(m.start() as i64,m.end() as i64)).unwrap_or((-1,-1));
        assert_eq!(re.is_match(&text),lo>=0);
        if args[2]=="verify"{println!("{id} {lo} {hi}");continue}
        let mut batch=1usize;
        let(mut calls,mut hits)=(0usize,0usize);
        let start=Instant::now();
        loop{
            for _ in 0..batch{hits+=black_box(re.is_match(&text)) as usize;}
            calls+=batch;
            let ns=start.elapsed().as_nanos();
            if batch < 256 && ns<100000 {batch*=2;}
            if ns>=80000000 {println!("{id} {lo} {hi} {ns} {calls} {hits}");break}
        }
    }
    Ok(())
}
