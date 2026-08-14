mod chat;
mod config;

use std::env;
use std::io::{self, Read};
use std::path::PathBuf;
use std::process;

fn main() {
    if let Err(e) = run() {
        eprintln!("error: {e}");
        process::exit(1);
    }
}

fn run() -> Result<(), String> {
    let mut args: Vec<String> = env::args().skip(1).collect();
    let mut config_path: Option<PathBuf> = None;

    if let Some(i) = args.iter().position(|a| a == "--config") {
        if i + 1 >= args.len() {
            return Err("--config requires a path".into());
        }
        config_path = Some(PathBuf::from(&args[i + 1]));
        args.drain(i..=i + 1);
    }

    let path = config_path.unwrap_or_else(default_config_path);
    let message = read_message(&args)?;
    if message.trim().is_empty() {
        return Err("message required (pass as args or via stdin)".into());
    }

    let cfg = config::File::load(&path)?;
    let resp = chat::handle(&cfg, &message)?;
    let out = serde_json::to_string_pretty(&resp).map_err(|e| e.to_string())?;
    println!("{out}");
    Ok(())
}

fn read_message(args: &[String]) -> Result<String, String> {
    if args.is_empty() || (args.len() == 1 && args[0] == "-") {
        let mut buf = String::new();
        io::stdin()
            .read_to_string(&mut buf)
            .map_err(|e| e.to_string())?;
        return Ok(buf);
    }
    Ok(args.join(" "))
}

fn default_config_path() -> PathBuf {
    let candidates = [
        PathBuf::from("config/roles.toml"),
        PathBuf::from("../../config/roles.toml"),
        PathBuf::from("../../../config/roles.toml"),
        PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("../../config/roles.toml"),
    ];
    for c in candidates {
        if c.exists() {
            return c;
        }
    }
    PathBuf::from("config/roles.toml")
}
