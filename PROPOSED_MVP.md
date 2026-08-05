# Proposed MVP (Sprint 1)

> Thin vertical slice to prove the security-first architecture.
> Feature-rich assistant capabilities come later — this sprint is about the trust boundary.

We will revisit and refine this list before locking direction.

## Core agents (minimum viable trust boundary)

- Chat agent (user-facing entry point, no privileged tools).
- Orchestration agent (receives escalations, routes subtasks, requests confirmation).
- One untrusted-content agent (e.g., web fetch/search).
- One privileged-action agent (e.g., local file read/write in a defined workspace).

## Security foundation (the whole point of the MVP)

- Each agent runs in an OS-level sandbox (container) with only explicitly mounted paths.
- Untrusted agent has no network egress except an approved path; privileged agent has no access to untrusted/public content.
- Structured, inspectable message-passing between agents (enforces one-way trust flow — no free-form text hand-offs).
- Human confirmation prompt before any privileged/high-impact action.
- Basic audit log of all agent I/O.

## Model support

- Runs on a local LLM (Ollama), with a tool-calling fallback so it works even without native function calling.
- One configurable cloud provider as an alternative.

## Interface

- A single local interface (CLI is enough) to send a request and see the response + confirmation prompts.

## Demonstrable end-to-end flow (definition of done)

User asks something requiring both untrusted and privileged work (e.g., "look up X on the web and save a summary to a file"); the request flows:

chat → orchestration → untrusted agent (isolated) → back to user / privileged agent

…with confirmation on the file write, and the untrusted content never reaching the privileged agent or orchestration as control input.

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
