# secure-agents Architecture

## Shape

Backend-only monorepo with **two parallel implementations** for a language bake-off:

| Path | Language | Day-1 surface |
|------|----------|---------------|
| [`backend/go-agent`](../backend/go-agent) | Go 1.23+ | CLI |
| [`backend/rust-agent`](../backend/rust-agent) | Rust (stable) | CLI |

No React frontend yet. HTTP (Echo / Axum) and gRPC (Go / Tonic) are planned once the product moves beyond CLI; architecture rules for those stacks are already installed under [`.cursor/rules/`](../.cursor/rules/).

## Product direction

Security-first personal assistant with config-composed agent **roles** (profile + tools), not job-specific agent classes. See:

- [`PROJECT_VISION.md`](../PROJECT_VISION.md)
- [`CODE_ARCHITECTURE.md`](../CODE_ARCHITECTURE.md)
- [`PROPOSED_MVP.md`](../PROPOSED_MVP.md)

## Shared config

Both CLIs load [`config/roles.toml`](../config/roles.toml) so behavior stays comparable during the bake-off.

## Shared CLI contract

```text
--config <path-to-roles.toml>   optional; defaults search for config/roles.toml
<message...>                    or stdin / "-"
```

JSON stdout (same fields in Go and Rust):

```json
{
  "impl": "go|rust",
  "role": "chat",
  "profile": "no-privilege",
  "action": "answer|escalate",
  "reply": "..."
}
```

Stub policy: escalate when the message contains keywords such as `search`, `web`, `file`, `write`, `email`, `calendar`; otherwise answer.

## Protobuf

[`protobuf/`](../protobuf/) holds a placeholder `agent.v1` contract for future HTTP/gRPC clients. Day-1 CLIs do not require generated stubs.

## Layout

```text
backend/go-agent/     Go CLI (+ future server entrypoints)
backend/rust-agent/   Rust CLI twin
config/               shared roles/profiles (TOML)
protobuf/             buf + .proto (future transports)
docs/                 architecture + decisions
.cursor/rules/        agent-dev-rules stack presets
```
