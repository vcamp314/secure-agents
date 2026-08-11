# Proposed MVP (Sprint 1)

> Thin vertical slice to prove the security-first architecture.
> Feature-rich assistant capabilities come later — this sprint is about the trust boundary.

We will revisit and refine this list before locking direction.

## Core roles (minimum viable trust boundary)

Roles are config compositions of a trust/privilege profile + granted tools — not separate
agent classes. Same generic runner; local entrypoint stands up all of these together for
the MVP. See [`CODE_ARCHITECTURE.md`](./CODE_ARCHITECTURE.md).

- Chat role (no-privilege + memory/escalate-style tools; user-facing entry).
- Orchestration role (control-plane: escalations, routing, confirmation).
- One untrusted-content worker role (e.g., profile + `web_fetch` / search).
- One privileged-action worker role (e.g., profile + local file read/write in a defined workspace).

## Security foundation (the whole point of the MVP)

- Each job runs in an OS-level sandbox (container/microVM) with only explicitly mounted paths.
- Untrusted worker has no network egress except an approved path; privileged worker has no access to untrusted/public content.
- Structured, inspectable message-passing between roles (enforces one-way trust flow — no free-form text hand-offs).
- Human confirmation prompt before any privileged/high-impact action.
- Basic audit log of all agent I/O.

## Model support

- Runs on a local LLM (Ollama), with a tool-calling fallback so it works even without native function calling.
- One configurable cloud provider as an alternative.

## Interface

- A single local interface (CLI is enough) to send a request and see the response + confirmation prompts.

## Demonstrable end-to-end flow (definition of done)

User asks something requiring both untrusted and privileged work (e.g., "look up X on the web and save a summary to a file"); the request flows:

chat → orchestration → untrusted worker (isolated) → back to user / privileged worker

…with confirmation on the file write, and the untrusted content never reaching the privileged worker or orchestration as control input.

## Explicitly out of scope for Sprint 1

- Memory / persistence
- Credential vault
- Scheduling
- Chat-channel integrations
- MCP ecosystem
- GUI
- Multimodal / OS control
- Multi-user

These come later once the boundary is proven.

## Open for later discussion

- Which specific untrusted capability (web fetch vs search) and privileged capability (file write vs another) to ship first.
- Concrete isolation runtime (Docker vs alternatives).
- Exact inter-agent message protocol shape.
