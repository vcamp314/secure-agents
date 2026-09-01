# secure-agents Architecture

## Shape

Backend-only monorepo with **two parallel implementations** for a language bake-off:

| Path | Language | Day-1 surface |
|------|----------|---------------|
| [`backend/go-agent`](../backend/go-agent) | Go 1.22+ | CLI (MVP vertical slice) |
| [`backend/rust-agent`](../backend/rust-agent) | Rust (stable) | CLI (stub) |

No React frontend yet. HTTP (Echo / Axum) and gRPC (Go / Tonic) are planned once the product moves beyond CLI; architecture rules for those stacks are already installed under [`.cursor/rules/`](../.cursor/rules/).

## Product direction

Security-first personal assistant with config-composed agent **roles** (profile + tools), not job-specific agent classes. See:

- [`PROJECT_VISION.md`](../PROJECT_VISION.md)
- [`CODE_ARCHITECTURE.md`](../CODE_ARCHITECTURE.md)
- [`PROPOSED_MVP.md`](../PROPOSED_MVP.md)

## Shared config

Both CLIs load [`config/roles.toml`](../config/roles.toml) so behavior stays comparable during the bake-off. Profiles declare isolation, egress, tool grants, and confirmation requirements.

## Go MVP flow (implemented)

The Go CLI runs a local all-in-one entrypoint: **chat → orchestrator → untrusted worker → confirmation → privileged worker**.

```text
--config <roles.toml>     optional
--workspace <dir>         privileged fs_write mount (default: ./workspace)
--audit-log <path>        optional JSONL audit log
--yes                     auto-approve privileged actions (non-interactive)
<message...>              or stdin / "-"
```

Demonstration request:

```text
look up X on the web and save a summary to notes.txt
```

1. **Chat** escalates (no privileged tools).
2. **Orchestrator** schedules an **untrusted-worker** job (`web_fetch` with egress allowlist).
3. Result is stored as an **artifact** (ID + safe summary only — raw HTML never becomes control input).
4. User is prompted to confirm **fs_write** (unless `--yes`).
5. **Privileged-worker** writes only the approved summary into `--workspace`.

JSON stdout extends the shared contract with optional `artifact`, `confirmation`, and `jobs` fields. Simple messages still return `action: answer`.

## Shared CLI contract (minimal)

```json
{
  "impl": "go|rust",
  "role": "chat",
  "profile": "no-privilege",
  "action": "answer|escalate|orchestrated|confirmation_denied",
  "reply": "..."
}
```

Rust twin remains on the stub escalate path until its MVP is implemented.

## Protobuf

[`protobuf/`](../protobuf/) holds a placeholder `agent.v1` contract for future HTTP/gRPC clients. Day-1 CLIs do not require generated stubs.

## Layout

```text
backend/go-agent/     Go CLI + MVP mechanism packages
backend/rust-agent/   Rust CLI twin (stub)
config/               shared roles/profiles (TOML)
protobuf/             buf + .proto (future transports)
docs/                 architecture + decisions
.cursor/rules/        agent-dev-rules stack presets
```
