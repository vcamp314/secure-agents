# Code Architecture

> Companion to [`PROJECT_VISION.md`](./PROJECT_VISION.md) and
> [`PROPOSED_MVP.md`](./PROPOSED_MVP.md). Describes *how the code is organized*, independent
> of *what any given agent is asked to do*. Provisional — for discussion, not locked.

## Guiding principle: compose roles from mechanism + data

Keep the **code** simple. Keep **named agent roles** (chat, orchestration, untrusted
worker, privileged worker, …) as first-class *operational* concepts — but implement them as
**compositions of shared building blocks**, not as separate agent class hierarchies.

### Reject at the code level
- ❌ `WebSearchAgent`, `EmailSummaryAgent`, `ChatAgent` subclasses with forked run loops
- ❌ Job-specific sandbox / egress / trust logic
- ❌ A new subsystem every time we invent a “kind of agent”

### Keep at the product / config / ops level
- ✅ Named **roles**: chat, orchestrator, untrusted-worker, privileged-worker, …
- ✅ Each role = a **security / privilege environment** + **granted skills/tools** (+ role
  policy or prompt)
- ✅ Topology (local all-in-one vs distributed nodes) chosen by **entrypoint config**

One-liner:

> **Roles are data. The runner is one. Topology is which roles a process is allowed to become.**

This is separation of mechanism from policy:

> **Mechanism** (isolation, tools, models, messaging, audit) lives in reusable,
> individually-auditable units.
> **Policy** (which trust env, which tools, which model, which role) is *data* composed at
> startup and at job time.

### Why this matters
- **Security is defined once, reused everywhere.** One sandbox builder, one egress enforcer,
  one secrets broker — audited once, not per agent type.
- **New capabilities are additive.** Adding “read calendar” = register a `calendar_read`
  tool + declare which profiles may use it. No new agent subsystem.
- **Roles stay flexible.** Chat, orchestration, and workers are real concepts we talk about
  and deploy — without baking them into the type system.
- **Local and distributed share one composition language.** The same role definitions run
  all-in-one on a laptop or as a subset on a cloud node via env/config.

## The core abstractions

```
Role            =  SecurityProfile  +  ToolGrant  +  RolePolicy/Prompt  (+ optional ModelBinding)
                   └── trust/priv     └── skills     └── how this role
                       environment        / tooling      behaves (data)

AgentInstance   =  Role  +  JobSpec
                   └── what this       └── what to do
                       process is          right now
```

- A **Role** is the long-lived *identity* of a configured agent (e.g. “chat”).
- An **AgentInstance** is a disposable binding of that role (or a one-shot profile+grant) to a
  concrete task — typically run inside a fresh sandbox/microVM, then destroyed.

Everything on the mechanism side is reusable code. Everything that distinguishes “chat” from
“untrusted web worker” is config.

## Functional units (the module map)

Each unit is defined by an **interface** (a capability contract), with one or more
interchangeable implementations. Nothing in a unit hard-codes a product role name except
where `config` / `policy` interpret role data.

| Unit | Responsibility (the *function*) | Interface, not role | Example impls |
|---|---|---|---|
| **`core`** | Shared domain types: `SecurityProfile`, `Role`, `JobSpec`, `Message`, `Identity`, `ToolSpec`, `Capability`, `Result`. Pure data + contracts, no I/O. | — | — |
| **`sandbox`** | Create/destroy an isolated execution environment for a given `SecurityProfile`. | `SandboxProvider` | Kata/Firecracker, Apple `container`, gVisor, (dev-only) Docker |
| **`net`** | Enforce egress: internal wiring, per-profile allowlist, metadata/internal-range blocking, DNS control, fail-closed. | `EgressGateway` | allowlist proxy, nftables backstop |
| **`secrets`** | Hold secrets outside sandboxes; inject credentials at the network boundary per `Identity`. | `CredentialBroker` | env-backed (dev), file/OS-keychain, future vault |
| **`tools`** | Capability units. Each tool declares required permissions + egress and runs *inside* a sandbox. Registered centrally, *granted* to roles at config time. | `Tool` | `web_fetch`, `fs_read`, `fs_write`, `memory_read`, `escalate` |
| **`models`** | Talk to an LLM; includes a tool-calling *fallback adapter* for local models without native function calling. | `ModelProvider` | Ollama, OpenAI-compatible, … |
| **`transport`** | Structured, schema-validated, size-bounded, single-writer message channel between host and sandboxes (and between nodes when distributed). | `MessageChannel` | pipe/stdio, RPC, two-DB SQLite |
| **`audit`** | Append-only, agent-unwritable record of every message + egress request. | `AuditSink` | file, sqlite |
| **`artifacts`** | Isolated store for untrusted content: raw content by ID; expose only ID + safe summary. | `ArtifactStore` | file+index |
| **`policy`** | Declarative rules: which profile may hold which tool, confirmation requirements, one-way trust-flow enforcement, which roles may schedule which others. | `PolicyEngine` | rule table |
| **`agent-runner`** | **The one generic in-sandbox process.** Binds granted tools + model, runs the loop, emits structured `Message`s. Never role-specific in code. | (binary) | single impl |
| **`orchestrator`** | Control-plane composition: routes requests, assembles instances, manages lifecycle, applies `policy`, drives confirmation. Configured as a role; implemented as trusted host-side mechanism (not “just another tool-using sandbox”). | (host service) | single impl |
| **`entrypoint`** | Reads deployment config / env, decides **which roles to stand up** in this process, wires shared services. | — | local all-in-one, worker-only, control-plane-only |
| **`cli`** | User interface: submit requests, view results, answer confirmations. | frontend | — |
| **`config`** | Profiles, roles, and grants as data — the only place role names and trust tiers are expressed. | data files / env | `profiles/*.toml`, `roles/*.toml`, env overrides |

> Trust tiers and role names (chat / orchestration / untrusted / privileged) live in
> **`config`**. `sandbox`, `net`, `secrets`, and `policy` *interpret* that data. They are
> **not** Go/Rust/Python types with divergent behavior per role.

## Roles = profile + tools (illustrative)

Roles are declarative compositions. Examples:

```toml
# profiles: the trust / privilege environment
[profile.no-privilege]
isolation = "microvm"           # or lighter for chat latency — TBD
egress    = "none"
secrets   = "none"
allowed_tools = ["memory_read", "escalate"]

[profile.untrusted-unprivileged]
isolation = "microvm"
egress    = "gateway:web-allowlist"
secrets   = "none"
allowed_tools = ["web_fetch"]
resources = { cpu = 1, mem = "512m", pids = 128, timeout = "60s" }

[profile.privileged]
isolation = "microvm"
egress    = "gateway:trusted-target-only"   # no public web
mounts    = ["user-docs:rw", "config:ro"]
allowed_tools = ["fs_read", "fs_write"]
requires_confirmation = ["fs_write"]

# roles: named combinations used by product + ops
[role.chat]
profile = "no-privilege"
tools   = ["memory_read", "escalate"]
# Policy/prompt (data): answer from memory if possible; else short ack + escalate.

[role.orchestrator]
# Control-plane role: scheduling, confirmation, trust-flow — host-side composition.
profile = "control-plane"
tools   = ["schedule_job", "request_confirmation"]

[role.untrusted-worker]
profile = "untrusted-unprivileged"
tools   = ["web_fetch"]

[role.privileged-worker]
profile = "privileged"
tools   = ["fs_read", "fs_write"]
```

### Example: chat role
No privileged tools. Skills/tools limited to deciding “can I answer from memory?” vs
“acknowledge and escalate to orchestration.” That *is* the chat agent — as composition, not
as a class.

### Example: orchestrator role
Still a **config-defined role**, but its capabilities are control-plane skills
(schedule / confirm / route), not calendar or web. It must not ingest raw untrusted content
as instructions. Implementation lives in the trusted host path because it *owns* lifecycle
of other instances — that is mechanism special-casing, not a second agent framework.

Adding a new product agent is usually: new role stanza (and maybe a new tool), reviewed
against `policy` — not a new class hierarchy.

## Entrypoint and deployment topology

The application **entrypoint** takes configuration (files and/or env) that declares which
roles this process should become.

### Local all-in-one
One machine runs every required role. Config lists the full set; entrypoint starts chat,
orchestrator, and local workers (each job still sandboxed per profile).

```text
entrypoint(local.yaml)
  → chat + orchestrator + untrusted-worker + privileged-worker
  → shared net / secrets / artifacts / audit on-box
```

### Distributed
Cloud/env injects a **subset** of the same role schema onto each node. The node only
instantiates what it is allowed to be. No job-specific service classes — the “job” of that
server is the privilege + tools combination it was given.

```text
node A (env): AGENT_ROLES=chat,orchestrator
node B (env): AGENT_ROLES=untrusted-worker   PROFILE=untrusted-unprivileged  TOOLS=web_fetch
node C (env): AGENT_ROLES=privileged-worker  PROFILE=privileged              TOOLS=fs_read,fs_write
```

Load balancers sit in front of **APIs / control plane / worker capacity**, not in front of
individual ephemeral microVMs.

### Isolation cell (every topology)
On each worker-capable host:

1. A thin sandbox host (`SandboxProvider` backend) runs on the node.
2. Orchestrator schedules a `JobSpec` for a role/profile.
3. Host boots a **fresh microVM** (default for strong isolation).
4. Generic `agent-runner` runs inside with that role’s tool grant.
5. MicroVM is destroyed when the job ends.

So: **yes, agents run inside microVMs on individual servers** — as ephemeral execution
cells, not as sticky long-lived “agent type” services behind an app LB.

Prefer **separate node pools** for untrusted vs privileged workers when leaving
single-machine scale (same microVM story, stronger co-tenancy boundary).

```text
                    ┌─────────────────────────────┐
 User / CLI  ──LB──▶│  API / chat / orchestrator  │  ← trusted control plane
                    └──────────────┬──────────────┘
                                   │ schedule JobSpec + role/profile
           ┌───────────────────────┼───────────────────────┐
           ▼                       ▼                       ▼
   Untrusted workers        Privileged workers        Shared services
   (spawn microVMs)         (spawn microVMs)          egress, secrets,
                                                      artifacts, audit,
                                                      model gateway
```

## How a request flows (mechanism composing policy)

Using the MVP end-to-end example ("look up X on the web, save a summary to a file"):

1. **`cli`** submits the user request to the **chat** role.
2. Chat (no-privilege + `memory_read` / `escalate`) answers from memory if it can; otherwise
   short ack + escalate to **orchestrator**.
3. **Orchestrator** builds `JobSpec`s and selects roles/profiles under **`policy`**
   (e.g. untrusted-worker + `web_fetch`).
4. **`sandbox`** spins up a fresh microVM; **`net`** wires egress; **`secrets`** injects
   nothing for untrusted work.
5. **`agent-runner`** (generic) runs inside, does the job, emits a structured `Result` over
   **`transport`**; **`audit`** records everything.
6. **`policy`** enforces one-way trust flow: untrusted result goes to user-facing display
   and/or **`artifacts`** (ID + safe summary) — **not** back into orchestrator as
   instructions.
7. For the file write, orchestrator schedules a **privileged-worker** job (`fs_write`, no
   public web); **`policy`** requires **confirmation** first. Same runner, different
   composition.

## Where the principle generalizes (and where it stops)

Apply “compose from units + data” to:
- **Tools** — defined by capability (`fs_write`), not by which role calls them.
- **Models** — one `ModelProvider`; Ollama vs cloud is an implementation.
- **Transport / audit / artifacts / secrets / sandbox / net** — interface-first, swappable.
- **Profiles, roles, policy** — data, composed at startup and at job time.
- **Deployment** — which roles a process becomes; same schema locally or in the cloud.

Deliberate exceptions (distinct *mechanism*, still config-addressable as roles):
- **`orchestrator`** is the trusted control plane: it schedules others and enforces
  trust-flow. Configured as a role; not implemented as a disposable untrusted sandbox peer.
- **`agent-runner`** is a single implementation so roles never fork the execution loop.
- **`entrypoint`** is the only place that maps deployment config → “which roles live here.”

## Suggested repository layout

```
/core          # domain types + interfaces (no I/O)
/sandbox       # SandboxProvider + backends
/net           # EgressGateway + allowlist/nftables
/secrets       # CredentialBroker
/tools         # Tool registry + individual capability units
/models        # ModelProvider + fallback adapter
/transport     # MessageChannel
/audit         # AuditSink
/artifacts     # ArtifactStore
/policy        # PolicyEngine (trust-flow, confirmation, grants)
/orchestrator  # control-plane: routing, lifecycle, composition
/agent-runner  # the single generic in-sandbox process
/entrypoint    # read config/env; stand up the roles for this process
/cli           # user interface
/config        # profiles + roles + grants (DATA)
```

## Open for later discussion

- Implementation language (footprint/perf — e.g. a compiled core).
- Exact `SecurityProfile` / `Role` schema and how strictly `policy` lints it
  (e.g. “untrusted ⇒ no secrets, no direct egress”).
- Whether chat uses full microVM isolation or a lighter profile for latency (voice).
- `Tool` execution contract: declaring egress/permission needs so `net` and `policy`
  enforce them automatically.
- Orchestrator ↔ sandbox-host RPC when workers are remote.
- Whether `orchestrator` and `agent-runner` share a message schema library or version it.
- How profiles/roles are signed/pinned so they can't be tampered with at rest.
- How far to separate untrusted vs privileged node pools in early distributed deploys.
