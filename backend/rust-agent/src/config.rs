use serde::Deserialize;
use std::collections::HashMap;
use std::fs;
use std::path::Path;

#[derive(Debug, Deserialize)]
pub struct File {
    pub profile: HashMap<String, Profile>,
    pub role: HashMap<String, Role>,
}

#[derive(Debug, Deserialize, Clone)]
#[allow(dead_code)] // loaded for shared schema parity with Go; used as MVP grows
pub struct Profile {
    pub isolation: Option<String>,
    pub allowed_tools: Option<Vec<String>>,
}

#[derive(Debug, Deserialize, Clone)]
pub struct Role {
    pub profile: String,
    #[allow(dead_code)]
    pub tools: Option<Vec<String>>,
}

impl File {
    pub fn load(path: impl AsRef<Path>) -> Result<Self, String> {
        let data = fs::read_to_string(path.as_ref()).map_err(|e| format!("read config: {e}"))?;
        let f: File = toml::from_str(&data).map_err(|e| format!("parse config: {e}"))?;
        f.validate()?;
        Ok(f)
    }

    pub fn validate(&self) -> Result<(), String> {
        if self.role.is_empty() {
            return Err("config: no roles defined".into());
        }
        let chat = self
            .role
            .get("chat")
            .ok_or_else(|| "config: missing role.chat".to_string())?;
        if chat.profile.is_empty() {
            return Err("config: role.chat missing profile".into());
        }
        if chat.profile != "control-plane" && !self.profile.contains_key(&chat.profile) {
            return Err(format!(
                "config: role.chat references unknown profile {:?}",
                chat.profile
            ));
        }
        Ok(())
    }

    pub fn chat_role(&self) -> Result<&Role, String> {
        self.role
            .get("chat")
            .ok_or_else(|| "config: missing role.chat".to_string())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::path::PathBuf;

    #[test]
    fn load_shared_roles_toml() {
        let path = PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("../../config/roles.toml");
        if !path.exists() {
            eprintln!("skip: shared config missing at {}", path.display());
            return;
        }
        let f = File::load(&path).expect("load");
        let chat = f.chat_role().expect("chat");
        assert_eq!(chat.profile, "no-privilege");
        assert!(chat.tools.as_ref().map(|t| !t.is_empty()).unwrap_or(false));
    }
}
