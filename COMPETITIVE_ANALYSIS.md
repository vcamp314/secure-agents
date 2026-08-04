# Competitive Gap Analysis

> Companion to [`PROJECT_VISION.md`](./PROJECT_VISION.md). This document reviews three
> comparable open-source agent projects and lists the features / implementation concepts
> they have that the current vision does **not** yet cover, prioritized and categorized so
> we can decide what is worth adopting for a security-first, local-first personal assistant.

## How to read this document
The goal is **not** to match every competitor feature (that is an explicit non-goal in the
vision). It is to make sure we are not missing anything *crucial*, and to be deliberate
about what we skip. Each gap is tagged with:

- **Category** — the primary lens it serves (see criteria below).
- **Priority** — `P0` adopt as a foundational requirement, `P1` strong candidate, `P2`
  later / optional, `P3` likely out of scope for our security model.
- **Seen in** — which competitor(s) demonstrate the concept.

### Evaluation criteria
The task suggested three lenses (security, quality of life, performance). While mapping the
competitors, four additional criteria proved worth evaluating against. Recommended full set:

1. **Security & Isolation** — protects the user's data, credentials, and host.
2. **Quality of Life (UX)** — makes the assistant pleasant and practical to use daily.
3. **Performance & Efficiency** — latency, memory/CPU footprint, local-model viability.
4. **Auditability & Observability** *(added)* — can a human verify what the agent did and
   detect misbehavior? For a security-first product this is nearly as important as isolation
   itself, and none of it is currently in the vision.
5. **Extensibility & Ecosystem Interop** *(added)* — standard protocols (MCP/ACP) so we
   inherit a tool ecosystem instead of building every integration. This is a force
   multiplier and also a *new attack surface*, so it belongs on the security radar too.
6. **Deployability & Operations** *(added)* — install/run story, self-hosting, lifecycle,
   concurrency, and reliability of long-running work.
7. **Multi-user / Access Control** *(added)* — identity, roles, and per-scope isolation. The
   vision is implicitly single-user; competitors show a richer permission model.

---

## Competitor snapshots

### NanoClaw (nanocoai/nanoclaw) — closest comparison
A lightweight, "small enough to audit" personal-assistant framework that runs Claude agents
in **mandatory isolated Linux containers** (Docker / Apple Containers), bridged to chat
platforms. Its security model is the most directly relevant to our vision and is the primary
source of the security gaps below. Key ideas: OS-level isolation as the trust boundary
(not prompt/permission checks), a host-side **credential vault** so agents never see API
keys, **network egress lockdown**, container hardening flags, a **two-SQLite-DB IPC** model
with a single-writer invariant (clean audit trail), per-group/per-session isolation of
memory, a "skills" (git-branch) extension model, and scheduled/interactive agent tools.

> Note on naming: **OpenClaw** is the larger, host-by-default TypeScript predecessor;
> **Nanobot** (HKUDS) is a ~4k-LOC Python reimplementation focused on chat channels, memory,
> and MCP; **NanoClaw** is the container-isolation-first variant. As the query notes, the
> Nano* variants are the more apt feature comparison than OpenClaw itself.

### Nanobot (HKUDS/nanobot)
Ultra-lightweight (~4k LOC, ~191MB RAM) self-hosted Python agent. Runs in WebUI, terminal,
or 10+ chat apps (Telegram, Discord, Slack, WeChat, email, Mattermost…). Native **MCP client
+ host**, long-term memory ("Dream"), **model routing with fallbacks**, multi-agent
delegation, **natural-language cron** scheduling, long-horizon `/goal` execution that
survives context compaction, an OpenAI-compatible API and a Python SDK (for evals/backends),
and a workspace-restriction flag to prevent path traversal.

### Goose (Block / Agentic AI Foundation)
General-purpose on-machine agent (Rust core, Electron desktop + CLI + API). Built on **MCP**
for 70+ tool extensions and **ACP** for multi-agent orchestration. 25+ LLM providers
including local (Ollama), can reuse existing Claude/ChatGPT subscriptions. **Recipes** (YAML
packaged, parameterized, shareable workflows with retry logic), built-in memory /
computer-controller / auto-visualizer extensions, session manager, OAuth handling for
authenticated extensions, **MCP Apps** (rich interactive UI), and custom/branded distros.

### Open Interpreter
Code-execution agent in the terminal (now built on Codex, provider-agnostic). Executes
natural language as **actual code** on the machine. Notable safety/UX concepts: **approval
modes** (`auto_run` defaults to human-in-the-loop), **Safe Mode** (Semgrep static analysis of
generated code *before* execution), a **sandbox** boundary + escalation approval, **Local
Mode** (Ollama + local vision via Moondream/EasyOCR, offline, reduced context window,
function-calling fallback for local models), **OS/GUI control** mode, session **resume**,
profiles, `AGENTS.md` project guidance, skills, hooks, and subagents.

---

## Category 1 — Security & Isolation (the core differentiator)
The vision states the *intent* ("agents should be physically unable to touch critical
systems," "isolation-based zero-trust") but does not specify the *mechanism*. Competitors —
NanoClaw especially — show concrete, battle-tested primitives.

| # | Gap / concept | Seen in | Category | Priority | Why it matters |
|---|---------------|---------|----------|----------|----------------|
| S1 | **Concrete isolation mechanism** — OS-level sandboxing (Docker / Apple Containers, optionally MicroVM/hypervisor) as *the* trust boundary, rather than in-prompt or app-level permission checks. Agents see only explicitly mounted paths. | NanoClaw | Security | **P0** | The vision's "isolation" is currently aspirational. This is the single most important missing implementation decision; everything else depends on it. |
| S2 | **Credential vault / broker** — agents never receive raw API keys or tokens; a host-side proxy injects auth at the network boundary per-agent identity, with rate limits and access policies. | NanoClaw (OneCLI Agent Vault) | Security | **P0** | Directly enables the vision's privileged/untrusted split: an untrusted agent can *use* a capability without ever being able to *exfiltrate* the secret behind it. |
| S3 | **Network egress control / allowlisting** — untrusted agents on an `--internal` network with no route to the internet except an approved gateway; refuse to start if lockdown can't be established. | NanoClaw | Security | **P0** | Closes the raw-socket exfiltration hole. Prompt-injection resistance is meaningless if a compromised agent can just open a socket and phone home. |
| S4 | **Container/process hardening defaults** — unprivileged user, read-only root FS, `cap-drop=ALL`, `no-new-privileges`, `pids-limit`, `--init`, strip setuid bits, ephemeral (`--rm`) per session. | NanoClaw | Security | **P0** | Defense-in-depth so a single compromised agent is a compromised *disposable container*, not a compromised host. |
| S5 | **Static analysis / policy scan of generated actions before execution** (e.g. Semgrep scan of generated code; policy checks on tool calls). | Open Interpreter (Safe Mode) | Security | **P1** | Complements prompt-injection *input* inspection with *output/action* inspection — the vision only covers the input side. |
| S6 | **Explicit code-execution sandbox model** — if/when the assistant runs code or shell, define where and how it is sandboxed and what escalation requires approval. | Open Interpreter, Nanobot (shell tool) | Security | **P1** | Code/shell execution is implied by "create/edit files" and "call APIs" but the vision never defines its sandbox — a likely blind spot. |
| S7 | **Filesystem/mount hardening details** — workspace restriction to prevent path traversal, symlink-trap awareness for host-written inbound files, config re-mounted read-only so an agent can't grant itself more. | NanoClaw, Nanobot | Security | **P1** | Concrete pitfalls the vision's high-level rules don't yet anticipate. |
| S8 | **Runtime threat detection** — monitor agent↔LLM↔host traffic for anomalies (injection reactions, unexpected tool calls, exfil attempts) as a live safety net. | NanoClaw (Noma integration writeups) | Security | **P2** | Extends the vision's "injection reaction as telemetry" idea into an active control. Valuable but heavier; layer after S1–S4. |
| S9 | **Per-session / per-scope disposability** — each conversation/task gets its own fresh sandbox; nothing persists past exit unless deliberately stored. | NanoClaw | Security | **P1** | Limits blast radius and cross-task contamination; reinforces the vision's memory-isolation stance. |

## Category 2 — Auditability & Observability (added criterion)
Currently absent from the vision beyond "injection incidents may be useful telemetry." For a
product whose entire pitch is trust, this is arguably a P0 gap.

| # | Gap / concept | Seen in | Category | Priority | Why it matters |
|---|---------------|---------|----------|----------|----------------|
| A1 | **Tamper-resistant audit log of all agent I/O** — e.g. NanoClaw's two-DB, single-writer SQLite IPC yields a clean, ordered log of every host↔agent exchange. | NanoClaw | Auditability | **P0** | Users delegating "meaningful work" must be able to answer "what did it actually do, and with what data?" Also the substrate for S8. |
| A2 | **Structured IPC / message-passing contract between agents** — a defined, inspectable protocol rather than free-form text hand-off. | NanoClaw (inbound/outbound DBs), Open Interpreter (structured message format) | Auditability / Security | **P0** | The vision asks "what communication protocol should exist between agent classes?" — this is the answer, and it doubles as the enforcement point for one-way trust flow. |
| A3 | **Reasoning/trace visibility & streaming progress** — mid-turn updates, tool-call traces, "why did it do that" debugging. | Goose, NanoClaw, Nanobot | Observability / QoL | **P1** | Trust and debuggability; also improves perceived latency (see P4). |
| A4 | **Small, auditable core as a design principle** — "small enough for a security team to review in minutes." | NanoClaw, Nanobot | Auditability | **P1** | Aligns with the vision's "isolation as a product feature." Worth stating explicitly as a constraint to prevent scope creep. |

## Category 3 — Extensibility & Ecosystem Interop (added criterion)
The vision describes tools/capabilities but no standard for them. Every competitor converged
on **MCP**.

| # | Gap / concept | Seen in | Category | Priority | Why it matters |
|---|---------------|---------|----------|----------|----------------|
| E1 | **Adopt MCP (Model Context Protocol) for tools/resources** — inherit a large existing tool ecosystem instead of hand-writing every integration. | All three | Extensibility | **P1** | Huge leverage for the vision's Phase 4 (email/calendar/cloud/API). But MCP servers are untrusted code + a new injection surface → must be mapped onto the trust tiers (which agent class may load which server, and behind the vault/egress controls). |
| E2 | **Agent-to-agent orchestration protocol** (ACP-style) — standard for the orchestration↔worker hand-off. | Goose (ACP), NanoClaw | Extensibility / Security | **P1** | Our multi-agent design *needs* a defined inter-agent protocol; adopting an existing one saves design effort and interop. Ties to A2. |
| E3 | **Skills / plugin model with controlled installation** — capabilities added on demand, no giant unvetted marketplace; skills are reviewable units. | NanoClaw (git-branch skills), Open Interpreter, Goose (extensions) | Extensibility | **P2** | Good growth path; NanoClaw's "no public marketplace, review before install" stance fits our security posture better than Goose's large marketplace. |
| E4 | **Sub-agent spawning with own workspace/memory** — orchestrator can create companion/collaborator agents dynamically. | NanoClaw (`create_agent`), Open Interpreter (subagents) | Extensibility | **P2** | Natural extension of our orchestration agent; defer until trust boundaries are proven. |
| E5 | **OpenAI-compatible API + SDK surface** — embed the assistant in other apps / run evals and benchmarks. | Nanobot, Goose | Extensibility / Deployability | **P2** | Enables the vision's Phase 5 benchmarking and third-party reuse. |

## Category 4 — Quality of Life / UX
Features that make it usable day-to-day. Mostly `P1`/`P2` — adopt after the security core.

| # | Gap / concept | Seen in | Category | Priority | Why it matters |
|---|---------------|---------|----------|----------|----------------|
| Q1 | **Interfaces beyond chat** — CLI, desktop app, WebUI, and/or embeddable API. Vision only implies a chat/voice front-end. | Goose, Nanobot, Open Interpreter | QoL | **P1** | The chat agent is described, but not how the user actually reaches it. Pick at least a local CLI + one GUI. |
| Q2 | **Session management** — persistent history, **resume last session**, per-thread isolation keys. | Open Interpreter (`resume`), Nanobot (`session_key`), Goose | QoL | **P1** | Table-stakes for a personal assistant; interacts with memory design (Phase 3). |
| Q3 | **Scheduled tasks / natural-language cron / long-horizon goals** — "remind me / do X every morning"; goals that survive context compaction. | Nanobot (`/goal`, NL cron), NanoClaw (`schedule_task`) | QoL | **P1** | A "personal assistant" is expected to act proactively on a schedule; also stresses memory/isolation design in useful ways. |
| Q4 | **Interactive clarification (blocking ask-user) + confirmation UX** — agent can pause and ask a question mid-task; approval prompts for risky actions. | NanoClaw (`ask_user_question`), Open Interpreter (approval modes) | QoL / Security | **P1** | The vision requires human confirmation but doesn't design the interaction; this is the mechanism (and overlaps S-tier). |
| Q5 | **Reusable, shareable, parameterized workflows** (Goose Recipes). | Goose | QoL | **P2** | Turns one-off sessions into repeatable automations; nice for power users. |
| Q6 | **Project/user instruction files** (`AGENTS.md`, profiles, custom instructions). | Open Interpreter, Goose | QoL | **P2** | Lets users tune behavior per context without code. |
| Q7 | **Chat-platform channel integrations** (Telegram/Slack/Discord/email/WhatsApp). | Nanobot, NanoClaw | QoL | **P3** | High reach, but each channel is an untrusted input surface — only after the untrusted-content tier is solid. |
| Q8 | **Multimodal input & GUI/OS automation** — vision/OCR, screen/mouse/keyboard control. | Open Interpreter (OS mode, local vision), Goose (computercontroller) | QoL | **P2/P3** | Powerful but among the most dangerous capabilities; must live entirely inside the strictest sandbox tier. |
| Q9 | **Onboarding: config wizard, tutorials, rich UI (MCP Apps)**. | Goose | QoL | **P3** | Polish; defer. |

## Category 5 — Performance & Efficiency
Especially relevant to the local-first, local-LLM requirement.

| # | Gap / concept | Seen in | Category | Priority | Why it matters |
|---|---------------|---------|----------|----------|----------------|
| P1 | **Local-model accommodations** — reduced context window, `max_tokens` tuning, and **function-calling fallback** (parse code/text when the local model lacks native tool-calling), local vision (Moondream/EasyOCR) for offline multimodal. | Open Interpreter (Local Mode) | Performance | **P0** | The vision *requires* local LLMs but doesn't address that small local models behave very differently (no reliable function calling, small context). This is essential for the requirement to be real. |
| P2 | **Model routing / per-role model selection / fallbacks** — cheap-fast model for the chat agent, stronger model for orchestration, local vs cloud per task, automatic fallback. | Nanobot, Goose | Performance / QoL | **P1** | Directly answers a vision Open Question ("how should local and cloud models be selected, swapped, or mixed per agent role?") and addresses the cost lesson in the vision's Background Notes. |
| P3 | **Context management: compaction / summarization that preserves long-horizon goals**. | Nanobot (goals survive compaction) | Performance | **P1** | The vision names context management as important but defers the memory agent's mechanics; compaction is the concrete technique. |
| P4 | **Perceived-latency features** — streaming responses, fast immediate acknowledgment, in-process tool servers to avoid IPC overhead (Goose spawns builtin MCP over in-memory streams). | Goose, Nanobot | Performance / QoL | **P1** | The vision explicitly wants the chat agent to feel responsive, especially for voice; these are the enabling techniques. |
| P5 | **Isolation startup cost management** — container wake/warm latency, keeping sandboxes warm vs. cold-start per task. | NanoClaw (`wakeContainer`) | Performance | **P2** | Strong isolation (S1) has a latency tax; plan for it rather than discovering it later. |
| P6 | **Runtime/footprint choice** — a compiled core (Rust) or a deliberately tiny runtime keeps memory/CPU low on the user's machine. | Goose (Rust), Nanobot (~191MB) | Performance | **P2** | Local-first means competing for the user's own resources; worth an explicit footprint target. |

## Category 6 — Deployability & Operations (added criterion)

| # | Gap / concept | Seen in | Category | Priority | Why it matters |
|---|---------------|---------|----------|----------|----------------|
| D1 | **Concurrency control & lifecycle management** — max concurrent sandboxes, per-scope queues, exponential-backoff retry on failed runs, automatic cleanup. | NanoClaw (GroupQueue) | Deployability | **P1** | Once multiple isolated agents exist, they must be scheduled and bounded; prevents resource exhaustion (also a security property). |
| D2 | **Trivial install / self-host story** — single process, `pip install … && start`, or single binary. | Nanobot, Goose | Deployability | **P2** | Adoption and "keep the architecture useful to others" (a stated development principle). |
| D3 | **Custom/branded distributions** — preconfigured providers/extensions. | Goose | Deployability | **P3** | Only relevant if we distribute to third parties. |

## Category 7 — Multi-user / Access Control (added criterion)

| # | Gap / concept | Seen in | Category | Priority | Why it matters |
|---|---------------|---------|----------|----------|----------------|
| M1 | **Identity & role model** — users, groups/workspaces, roles (Owner/Admin), and per-scope membership controlling capability access. | NanoClaw (`user_roles`, `agent_group_members`) | Access Control | **P2** | The vision is implicitly single-user. If shared or multi-tenant use is ever in scope, capability access must be tied to identity — worth an explicit decision even if the answer is "single-user for now." |

---

## Recommended prioritization (rollup)

**Adopt as foundational (P0) — these make the security-first vision real and are currently
unspecified:**
- S1 concrete isolation mechanism (containers/MicroVM as the trust boundary)
- S2 credential vault / secret broker (agents never hold raw secrets)
- S3 network egress control for untrusted agents
- S4 container/process hardening defaults
- A1 tamper-resistant audit log + A2 structured inter-agent IPC protocol
- P1 local-model accommodations (context limits, tool-calling fallback, local vision)

**Strong near-term candidates (P1):** S5–S7, S9, A3–A4, E1–E2, Q1–Q4, P2–P4, D1.

**Later / optional (P2):** S8, E3–E5, Q5–Q6, Q8, P5–P6, D2, M1.

**Probably out of scope or gated behind maturity (P3):** Q7 (chat-channel sprawl), Q9,
D3 — and by our own non-goals, feature-parity for its own sake.

## How this maps back to the vision's phases
- **Phase 1 (architecture):** decide S1–S4 (isolation, vault, egress, hardening) and A2/E2
  (the inter-agent protocol). These answer three of the vision's Open Questions directly
  (trust levels/capability profiles, inter-agent protocol, human-confirmation model).
- **Phase 2 (minimal prototype):** implement one isolated untrusted agent + one privileged
  agent *using* S1/S2/A1, plus Q4 (confirmation) and P1 (local model works at all).
- **Phase 3 (memory):** fold in A1 audit log, P3 compaction, Q2 sessions, S9 disposability.
- **Phase 4 (capability expansion):** E1 MCP (mapped onto trust tiers), Q3 scheduling, Q8
  gated carefully.
- **Phase 5 (benchmark/refine):** E5 SDK/evals, P2/P4/P5/P6 performance, S8 runtime detection.

## Things competitors do that we should deliberately *not* copy
- **Host-by-default execution** (classic OpenClaw): contradicts isolation-first; NanoClaw's
  mandatory-sandbox stance is the right lesson.
- **Large unvetted extension/skill marketplaces** (Goose-style breadth): expands attack
  surface; prefer reviewed, on-demand skills (E3).
- **`auto_run` / full autonomy by default and broad OS control** (Open Interpreter OS mode):
  keep human-in-the-loop and gate OS/GUI control behind the strictest tier (aligns with the
  vision's non-goal of "broad, unsafe autonomy").
- **Free-form text hand-offs between agents:** use a structured, inspectable protocol (A2)
  so untrusted output cannot silently become a control channel.
