use regex::bytes::Regex;
use std::{env,fs,time::{Duration,Instant}};

fn main() -> Result<(),Box<dyn std::error::Error>> {
    let args:Vec<_>=env::args().collect();
    let text=fs::read(&args[1])?;
    let verify=args[3]=="verify";
    for (id,expr) in fs::read_to_string(&args[2])?.lines().enumerate(){
        let re=Regex::new(expr)?;
        let scan=|| {
            let mut count=0;
            let mut sum=0;
            for m in re.find_iter(&text) {
                if verify {println!("{} {} {}",id,m.start(),m.end());}
                count+=1;
                sum+=m.len();
            }
            (count,sum)
        };
        let (n,total)=scan();
        if verify {continue}
        let start=Instant::now();
        for i in 1.. {
            assert_eq!(scan(),(n,total));
            let elapsed=start.elapsed();
            if elapsed>=Duration::from_millis(100){
                println!("{} {} {} {} {}",id,n,total,elapsed.as_nanos(),i);
                break
            }
        }
    }
    Ok(())
}
