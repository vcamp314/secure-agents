# Proposed MVP (Sprint 1)

> Thin vertical slice to prove the security-first architecture.
> **Scope discipline:** capabilities stay minimal, but the *security architecture is
> full-strength from day one — no compromises.* We deliberately keep the feature surface
> small so we can afford to make the trust boundary uncompromising.

We will revisit and refine this list before locking direction.

## Guiding principle

Security is not a later hardening pass. Every agent is treated as potentially compromised
(prompt injection, malicious content, buggy tool). The system must remain safe **even if an
agent is fully owned by an attacker.** The bar for Sprint 1 is: *a compromised agent is a
compromised disposable sandbox — it cannot reach the host kernel, the network, secrets,
other agents, or the user's data beyond its explicit grant.*

## Core agents (minimum viable trust boundary)

- Chat agent (user-facing entry point, no privileged tools).
- Orchestration agent (receives escalations, routes subtasks, requests confirmation).
- One untrusted-content agent (e.g., web fetch/search).
- One privileged-action agent (e.g., local file read/write in a defined workspace).

---

## Security foundation (the whole point of the MVP)

### 1. Kernel-level isolation — hardware-virtualized by default

- Each agent runs in its **own microVM with a separate guest kernel and a hypervisor
  boundary** — not a plain shared-kernel container. Default runtime: **Kata Containers**
  (Firecracker/QEMU) on Linux; **Apple `container`** (per-container microVM) on macOS. This
  means a kernel exploit inside an agent does **not** reach the host kernel.
- **gVisor (`runsc`)** applied as an additional syscall-interception layer where a full
  microVM is impractical, so there is never a bare shared-kernel container in the design.
- A restrictive **seccomp profile** (deny-by-default syscall allowlist) is applied inside
  each sandbox as defense-in-depth on top of the VM boundary.
- One sandbox per agent role; **ephemeral (`--rm`)** — created per task/session, destroyed
  on exit, nothing persists or cross-contaminates.

### 2. Process & filesystem hardening (applied unconditionally, no per-agent override)

- Runs as an **unprivileged user** (never root), `--cap-drop=ALL`,
  `--security-opt no-new-privileges`, `--init`.
- **Read-only root filesystem.** The only writable location is a per-session workspace and a
  scratch **tmpfs mounted `noexec,nosuid,nodev`**.
- **Minimal mounts only.** No host home dir, no `~/.ssh`, no Docker/container socket, no host
  config. The agent's own config/instructions are re-mounted **read-only** so it cannot
  rewrite them to grant itself more.
- **Symlink-safe host writes:** anything the host writes into an agent-owned inbox uses
  `O_NOFOLLOW` + path validation so a compromised agent can't plant a symlink to redirect a
  host write (symlink-trap defense).
- Base images are **minimal/distroless, pinned by digest**; setuid bits stripped from
  bundled binaries; dependencies pinned.

### 3. Network egress — deny-by-default, gateway-mediated

- Every agent sandbox is placed on an **internal-only network with no route to the
  internet** (`--internal`). A raw socket to an arbitrary address goes nowhere — env-var
  proxies are treated as convenience only, never as the boundary.
- All permitted external access flows through a **per-tier egress gateway** that is the only
  reachable hop. The gateway enforces:
  - **Domain/endpoint allowlist** (L7 proxy) appropriate to the tier.
  - **Block internal ranges and cloud metadata** (RFC1918, link-local,
    `169.254.169.254`/`fd00:ec2::254`) — prevents SSRF into host/infra.
  - **Controlled DNS** (agent cannot resolve arbitrary domains itself).
  - **Full egress audit log** and per-turn rate / payload-size limits (blunts exfiltration).
- **L3/L4 default-drop firewall (`nftables`)** as a belt-and-suspenders backstop even if the
  network is misconfigured. Agents are non-root without `NET_ADMIN`, so they cannot add
  routes or rewrite firewall rules to escape.
- **Fail closed:** if egress lockdown cannot be established, the agent is **not started.**
- Per-tier profiles:
  - *Untrusted web agent:* reaches the web only via the logging gateway; internal/metadata
    targets blocked; holds no secrets.
  - *Privileged agent:* **no public-web egress at all** — only a narrow route to the one
    trusted target it operates.
  - *Chat / orchestration agents:* reach only the local model server; no external egress.

### 4. Secrets never enter an agent sandbox

- No API keys or tokens are mounted or passed as env vars into any agent (env is visible via
  `/proc`, logs, crash dumps). Secrets live only on the host/gateway.
- The **egress gateway injects credentials at the network boundary** per agent identity, so
  agents can *use* a capability without ever being able to *read or exfiltrate* the secret.
  (Minimal broker now; full vault features later.)
- Includes the **cloud LLM provider key** — cloud model calls route through the gateway too,
  so the key is brokered and every call is logged.

### 5. Inter-agent communication & trust flow

- **Host-mediated only.** Agents cannot address or connect to each other; the host
  orchestrator routes all messages. There are **no shared writable mounts** between agents.
- Messages use a **structured, schema-validated, size-bounded** format over a single-writer
  channel — no free-form text hand-offs. Untrusted output is carried as **data, never as
  instructions.**
- **One-way trust flow enforced by the host:** results from the untrusted agent are returned
  to the **user-facing layer** or written to an **isolated artifact store (ID + safe
  summary)** — they are **never fed back into orchestration or the privileged agent as
  control input.**

### 6. Human confirmation

- Explicit user confirmation is required **before any privileged / high-impact action**
  (e.g., the file write). The prompt shows exactly what will happen.

### 7. Auditability

- **Append-only, host-side audit log** that agents cannot modify, covering all inter-agent
  messages and all egress requests — the record of "what did it actually do, with what data."

### 8. Resource / DoS limits

- Per-agent **cgroup CPU + memory caps, `--pids-limit`** (fork-bomb backstop), **workspace
  disk quota**, **per-turn execution timeout**, and a **host-level concurrency cap** on
  simultaneous sandboxes.

### 9. Supporting services are isolated too

- The **local model server (Ollama)** runs in its own sandbox with **no internet egress**;
  agents reach it only over the controlled internal path (models are not embedded in each
  agent sandbox).
- The **host orchestrator** is the trusted core and stays outside the sandboxes; it runs
  non-root, never ingests untrusted content as instructions, and only routes typed data.

## Model support

- Runs on a local LLM (Ollama), with a tool-calling fallback so it works even without native
  function calling.
- One configurable cloud provider as an alternative — its key brokered via the gateway
  (§4), never handed to an agent.

## Interface

- A single local interface (CLI is enough) to send a request and see the response +
  confirmation prompts.

## Demonstrable end-to-end flow (definition of done)

User asks something requiring both untrusted and privileged work (e.g., "look up X on the
web and save a summary to a file"); the request flows:

chat → orchestration → untrusted agent (isolated microVM) → back to user / privileged agent

…with confirmation on the file write, and the untrusted content never reaching the
privileged agent or orchestration as control input.

**Security acceptance checks (part of "done"):**

- From inside the untrusted agent, an attempt to reach an arbitrary internet host, an
  internal IP, or `169.254.169.254` **fails**; only the gateway path works.
- No secret/API key is present in any agent sandbox's env, mounts, or filesystem.
- Injected instructions in the fetched web content do **not** alter orchestration or trigger
  the privileged action without user confirmation.
- Killing/compromising an agent leaves the host, other agents, and un-mounted user data
  untouched; the sandbox is disposable.

## Attack-surface checklist (must all be handled in Sprint 1)

| Attack surface | Mitigation | Section |
|---|---|---|
| Host kernel exploit / container breakout | Per-agent microVM (Kata/Firecracker/Apple) + gVisor + seccomp | §1 |
| Privilege escalation in sandbox | Non-root, cap-drop ALL, no-new-privileges, strip setuid | §1–2 |
| Reading host files / secrets on disk | Read-only root, minimal mounts, no home/.ssh/socket | §2 |
| Symlink / path-traversal write redirection | O_NOFOLLOW + path validation, workspace confinement | §2 |
| Data exfiltration via raw socket | Internal-only network, no route out, nftables default-drop | §3 |
| SSRF into host/cloud metadata | Block RFC1918 + link-local + metadata IPs at gateway | §3 |
| Second-stage payload fetch / C2 | Egress allowlist + DNS control + fail-closed | §3 |
| Secret theft from env / logs / crash | No secrets in sandbox; gateway-side credential injection | §4 |
| Prompt injection → privileged action | One-way trust flow, data-not-instructions, human confirm | §5–6 |
| Untrusted content poisoning trusted agents | Host-mediated typed IPC; artifact store + safe summary | §5 |
| Tampering with the record | Append-only host-side audit log agents can't write | §7 |
| Resource exhaustion / DoS | cgroup CPU/mem, pids-limit, disk quota, timeouts, concurrency cap | §8 |
| Supply-chain (base image / deps) | Distroless, digest-pinned images, pinned deps | §2 |
| Compromised model channel | Isolated model server with no internet egress | §9 |

## Explicitly out of scope for Sprint 1 (capability, not security)

- Memory / persistence
- Advanced credential vault features (rotation, fine-grained policies) — a *minimal* broker
  is in scope (§4)
- Scheduling
- Chat-channel integrations
- MCP ecosystem
- GUI
- Multimodal / OS control
- Multi-user

These come later once the boundary is proven. **Note:** none of these deferrals weaken the
security posture — they simply narrow *what the assistant can do*, not *how safely it does
it*.

## Open for later discussion

- Which specific untrusted capability (web fetch vs search) and privileged capability (file
  write vs another) to ship first.
- microVM runtime choice: Kata Containers + Firecracker vs QEMU vs Apple `container`
  (per-OS), and where gVisor is the pragmatic fallback.
- Egress gateway implementation (off-the-shelf L7 proxy vs small custom broker).
- Exact inter-agent message schema and the artifact-store format.

## Honest note on cost of "no compromises"

Choosing microVM isolation, a mediated egress gateway, and credential brokering up front adds
real build complexity versus a plain-Docker MVP (extra runtime, a gateway service, and
per-tier network wiring). That is an accepted trade to avoid retrofitting security later; the
capability scope is kept intentionally tiny to absorb it.
