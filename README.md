# secure-agents

Secure AI personal assistant — local-first, isolation-based, config-composed agent roles.

This repo currently runs a **Go vs Rust bake-off**: two parallel CLI implementations sharing the same config. We will converge on one language after MVP evaluation.

## Quickstart

From the repo root:

```bash
# Go CLI — simple chat
cd backend/go-agent
go run ./cmd/cli --config ../../config/roles.toml "hello"

# Go CLI — full MVP flow (web fetch + confirmed file write)
go run ./cmd/cli --config ../../config/roles.toml --yes --workspace ./workspace \
  "look up secure agents on the web and save a summary to notes.txt"

# Rust CLI (stub escalate only)
cd backend/rust-agent
cargo run -- --config ../../config/roles.toml "hello"
cargo run -- --config ../../config/roles.toml "please search the web"
```

### Tests

```bash
cd backend/go-agent && go test ./...
cd backend/rust-agent && cargo test
```

### Protobuf (optional)

```bash
cd protobuf && buf lint   # requires buf CLI
```

## Docs

| Doc | Purpose |
|-----|---------|
| [docs/architecture.md](docs/architecture.md) | Repo shape, CLI contract, layout |
| [docs/decisions.md](docs/decisions.md) | Bake-off and CLI-first ADRs |
| [PROJECT_VISION.md](PROJECT_VISION.md) | Product vision and security model |
| [CODE_ARCHITECTURE.md](CODE_ARCHITECTURE.md) | Roles, modules, local vs distributed |
| [PROPOSED_MVP.md](PROPOSED_MVP.md) | Sprint 1 trust-boundary slice |
| [COMPETITIVE_ANALYSIS.md](COMPETITIVE_ANALYSIS.md) | Competitive notes |

## Cursor rules / agents

Stack rules live in [`.cursor/rules/`](.cursor/rules/) (from [agent-dev-rules](https://github.com/vcamp314/agent-dev-rules)). Critic agent prompts are in [`.cursor/agents/`](.cursor/agents/); sync copies to `~/.cursor/agents/` if your Cursor setup expects user-level agents.
