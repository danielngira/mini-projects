use std::env;
use std::fs;

struct Config{
    query: String,
    file_path: String,
}

impl Config{
    fn new(args: &[String]) -> Config{
        if args.len() < 3{
            panic!("not enough arguments")
        }

        Config{
            query: args[1].clone(),
            file_path: args[2].clone(),
        }
    }
}

fn main() {
    let args: Vec<String> = env::args().collect();
    let config = Config::new(&args);

    println!("searching for {}", config.query);
    println!("in file {}", config.file_path);

    let contents = fs::read_to_string(config.file_path)
        .expect("should have been able to read the file");

    println!("with text:\n{contents}");
}
