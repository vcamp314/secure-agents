use crate::config::File;
use serde::ser::{SerializeStruct, Serializer};
use serde::Serialize;

/// Shared CLI JSON contract (same fields as the Go twin).
#[derive(Debug, PartialEq, Eq)]
pub struct Response {
    pub impl_name: String,
    pub role: String,
    pub profile: String,
    pub action: String,
    pub reply: String,
}

impl Serialize for Response {
    fn serialize<S>(&self, serializer: S) -> Result<S::Ok, S::Error>
    where
        S: Serializer,
    {
        let mut state = serializer.serialize_struct("Response", 5)?;
        state.serialize_field("impl", &self.impl_name)?;
        state.serialize_field("role", &self.role)?;
        state.serialize_field("profile", &self.profile)?;
        state.serialize_field("action", &self.action)?;
        state.serialize_field("reply", &self.reply)?;
        state.end()
    }
}

pub fn handle(cfg: &File, message: &str) -> Result<Response, String> {
    let role = cfg.chat_role()?;
    let (action, reply) = if needs_escalation(message) {
        (
            "escalate",
            "Stub chat ack: looking that up via orchestration.",
        )
    } else {
        ("answer", "Stub chat reply: handled without tools.")
    };
    Ok(Response {
        impl_name: "rust".into(),
        role: "chat".into(),
        profile: role.profile.clone(),
        action: action.into(),
        reply: reply.into(),
    })
}

fn needs_escalation(message: &str) -> bool {
    let lower = message.to_lowercase();
    ["search", "web", "file", "write", "email", "calendar"]
        .iter()
        .any(|kw| lower.contains(kw))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::config::{File, Profile, Role};
    use std::collections::HashMap;

    fn sample_cfg() -> File {
        let mut profile = HashMap::new();
        profile.insert(
            "no-privilege".into(),
            Profile {
                isolation: Some("none".into()),
                allowed_tools: Some(vec!["memory_read".into(), "escalate".into()]),
            },
        );
        let mut role = HashMap::new();
        role.insert(
            "chat".into(),
            Role {
                profile: "no-privilege".into(),
                tools: Some(vec!["memory_read".into(), "escalate".into()]),
            },
        );
        File { profile, role }
    }

    #[test]
    fn answer_vs_escalate() {
        let cfg = sample_cfg();
        let ans = handle(&cfg, "hello there").unwrap();
        assert_eq!(ans.action, "answer");
        assert_eq!(ans.impl_name, "rust");
        assert_eq!(ans.role, "chat");

        let esc = handle(&cfg, "please search the web for X").unwrap();
        assert_eq!(esc.action, "escalate");
    }
}
