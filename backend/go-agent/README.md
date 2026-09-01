# go-agent

Go implementation of the secure-agents MVP CLI (local all-in-one entrypoint).

## Quickstart

From the repo root:

```bash
cd backend/go-agent

# Simple chat (no escalation)
go run ./cmd/cli --config ../../config/roles.toml "hello"

# Full MVP flow: web fetch → confirmation → privileged file write
go run ./cmd/cli --config ../../config/roles.toml --yes --workspace ./workspace \
  "look up secure agents on the web and save a summary to notes.txt"
```

### CLI flags

| Flag | Purpose |
|------|---------|
| `--config` | Path to `roles.toml` (default: search upward for `config/roles.toml`) |
| `--workspace` | Directory for privileged `fs_read` / `fs_write` (default: `./workspace`) |
| `--audit-log` | Optional JSONL audit log path |
| `--yes` | Auto-approve privileged confirmations (non-interactive) |

Without `--yes`, the CLI prompts on stderr before `fs_write`.

## Tests

```bash
go test ./...
```

## Module layout

Mechanism packages follow [`CODE_ARCHITECTURE.md`](../../CODE_ARCHITECTURE.md):

```text
internal/
  core/           domain types (Message, JobSpec, Intent)
  config/         roles.toml loader
  audit/          append-only audit sink
  artifacts/      untrusted content store (ID + safe summary)
  policy/         trust-flow + tool grants + confirmation rules
  net/            egress allowlist gateway
  tools/          web_fetch, fs_read, fs_write, …
  sandbox/        DevProvider (in-process; microVM backends later)
  agentrunner/    generic in-sandbox tool loop
  orchestrator/   control-plane scheduling + confirmation
  entrypoint/     local all-in-one wiring
  features/chat/  user-facing chat role
cmd/cli/          CLI entrypoint
```

## Further reading

- [docs/architecture.md](../../docs/architecture.md) — repo-wide architecture
- [PROPOSED_MVP.md](../../PROPOSED_MVP.md) — Sprint 1 trust-boundary slice
