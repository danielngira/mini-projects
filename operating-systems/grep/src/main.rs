use grep::search;

use std::env;
use std::fs;
use std::process;
use std::error::Error;

struct Config{
    query: String,
    file_path: String,
}

impl Config{
    fn build(args: &[String]) -> Result<Config, &'static str>{
        if args.len() < 3{
            return Err("not enough arguments");
        }

        Ok(Config{
            query: args[1].clone(),
            file_path: args[2].clone(),
        })
    }
}

fn run(config: Config) -> Result<(), Box<dyn Error>>{
    let contents = fs::read_to_string(config.file_path)?;

    for line in search(&config.query, &contents){
        println!("{}", line)
    }

    Ok(())
}

fn main() {
    let args: Vec<String> = env::args().collect();
    let config = Config::build(&args)
        .unwrap_or_else(|err|{
            println!("problem parsing arguments: {}", err);
            process::exit(1);
        });

    if let Err(e) = run(config){
        println!("application error: {e}");
        process::exit(1);
    }
}
