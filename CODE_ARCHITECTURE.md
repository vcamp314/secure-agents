# Code Architecture

> Companion to [`PROJECT_VISION.md`](./PROJECT_VISION.md) and
> [`PROPOSED_MVP.md`](./PROPOSED_MVP.md). Describes *how the code is organized*, independent
> of *what any given agent is asked to do*. Provisional — for discussion, not locked.

## Guiding principle: define functional units, not jobs

Agents (and everything else) are decomposed by **function / capability / trust profile**,
**not** by the task they happen to perform.

- ❌ We do **not** write a `WebSearchAgent` or an `EmailSummaryAgent` class.
- ✅ We write **one generic agent runtime** and a set of **security profiles** (e.g.
  *untrusted-unprivileged*, *privileged*). At runtime the host hands an instance a **job**:
  a profile to run under, a set of granted tools, a model binding, and a task spec.

A "web search agent" is therefore *emergent configuration* — an instance of the
**untrusted-unprivileged** profile, granted the `web_fetch` tool, given the job "search for
X" — not a distinct code path.

This is the classic **separation of mechanism from policy**, applied everywhere it can be:

> **Mechanism** (how the system enforces isolation, runs tools, talks to models, moves
> messages) lives in reusable, individually-auditable units.
> **Policy** (which trust tier, which tools, which model, which task) is *data* composed at
> runtime.

### Why this matters here specifically
- **Security is defined once, reused everywhere.** There is exactly one place that builds a
  sandbox, one that enforces egress, one that brokers secrets. That is the "small enough to
  audit" property from the vision — you review the isolation mechanism *once*, not per agent.
- **New capabilities are additive, not structural.** Adding "read calendar" later = register
  a `calendar_read` tool + declare which profile may use it. No new agent subsystem, no new
  trust-boundary code to get wrong.
- **Trust tiers are declarative and testable.** A profile is data; we can diff it, lint it,
  and write tests that assert "this profile cannot reach the network."
- **Instances are disposable.** An agent instance is a profile + job bound together for one
  task, then destroyed — matching the ephemeral-sandbox stance in the MVP.

## The core abstraction

```
AgentInstance  =  SecurityProfile  +  ToolGrant  +  ModelBinding  +  JobSpec
                  └── how isolated   └── what it   └── which LLM   └── what to do
                      (mechanism)        may do        (mechanism)     (policy/data)
```

Everything below the line is a reusable functional unit. Everything to the right is data
assembled by the host at runtime.

## Functional units (the module map)

Each unit is defined by an **interface** (a capability contract), with one or more
interchangeable implementations. Nothing in a unit knows what job an agent is doing.

| Unit | Responsibility (the *function*) | Interface, not job | Example impls |
|---|---|---|---|
| **`core`** | Shared domain types: `SecurityProfile`, `TrustTier`, `JobSpec`, `Message`, `Identity`, `ToolSpec`, `Capability`, `Result`. Pure data + contracts, no I/O. | — | — |
| **`sandbox`** | Create/destroy an isolated execution environment for a given `SecurityProfile`. | `SandboxProvider` | Kata/Firecracker, Apple `container`, gVisor, (dev-only) Docker |
| **`net`** | Enforce egress: internal network wiring, per-profile allowlist, metadata/internal-range blocking, DNS control, fail-closed. | `EgressGateway` | allowlist proxy, nftables backstop |
| **`secrets`** | Hold secrets outside sandboxes; inject credentials at the network boundary per `Identity`. | `CredentialBroker` | env-backed (dev), file/OS-keychain, future vault |
| **`tools`** | A **capability unit**. Each tool declares required permissions + egress and runs *inside* a sandbox. Registered centrally, *granted* to instances at runtime. | `Tool` | `web_fetch`, `fs_read`, `fs_write` |
| **`models`** | Talk to an LLM; includes a tool-calling *fallback adapter* for local models without native function calling. | `ModelProvider` | Ollama, OpenAI-compatible, … |
| **`transport`** | Structured, schema-validated, size-bounded, single-writer message channel between host and sandboxes. | `MessageChannel` | pipe/stdio, two-DB SQLite |
| **`audit`** | Append-only, agent-unwritable record of every message + egress request. | `AuditSink` | file, sqlite |
| **`artifacts`** | Isolated store for untrusted content: keep raw content by ID, expose only ID + safe summary. | `ArtifactStore` | file+index |
| **`policy`** | Declarative rules: which profile may hold which tool, confirmation requirements, one-way trust-flow enforcement. | `PolicyEngine` | rule table |
| **`agent-runner`** | **The one generic in-sandbox process.** Receives a `JobSpec`, binds granted tools + model, runs the loop, emits structured `Message`s. Parameterized, never job-specific. | (binary) | single impl |
| **`orchestrator`** | Host-side core (outside all sandboxes): routes requests, assembles `AgentInstance`s, manages lifecycle/concurrency, applies `policy`, drives confirmation. | (host service) | single impl |
| **`cli`** | User interface: submit requests, view results, answer confirmations. | frontend | — |
| **`config`** | The **profiles and grants as data** — the only place "untrusted" vs "privileged" is expressed. | data files | `profiles/*.toml` |

> Note the trust tiers (chat / orchestration / untrusted / privileged) appear only in
> `config` as data, and are *interpreted* by `sandbox`, `net`, `secrets`, and `policy`. They
> are **not** Go/Rust/Python types with behavior. That is the whole point.

## Security profile = data, not code

A profile is a declarative description consumed by the mechanism units. Illustrative shape:

```toml
[profile.untrusted-unprivileged]
isolation      = "microvm"          # sandbox: strongest by default
seccomp        = "deny-by-default"
root_fs        = "read-only"
mounts         = ["workspace:rw", "config:ro"]
egress         = "gateway:web-allowlist"   # net: only via logging gateway
secrets        = "none"                     # secrets: holds nothing
allowed_tools  = ["web_fetch"]              # policy: capability ceiling
resources      = { cpu = 1, mem = "512m", pids = 128, timeout = "60s" }

[profile.privileged]
isolation      = "microvm"
egress         = "gateway:trusted-target-only"   # no public web
mounts         = ["user-docs:rw", "config:ro"]
allowed_tools  = ["fs_read", "fs_write"]
requires_confirmation = ["fs_write"]        # policy: human gate
```

Adding a new trust tier or capability is an edit to `config`, reviewed against `policy` —
not a new class hierarchy.

## How a request flows (mechanism composing policy)

Using the MVP end-to-end example ("look up X on the web, save a summary to a file"):

1. **`cli`** submits the user request to **`orchestrator`**.
2. **`orchestrator`** builds a `JobSpec` and selects the **untrusted-unprivileged** profile,
   granting only `web_fetch` (checked against **`policy`**).
3. **`sandbox`** spins up a fresh microVM for that profile; **`net`** wires it to the egress
   gateway with the web allowlist; **`secrets`** injects nothing.
4. **`agent-runner`** (generic) runs inside, binds the `web_fetch` tool + model, does the
   job, emits a structured `Result` over **`transport`**; **`audit`** records everything.
5. **`policy`** enforces one-way trust flow: the untrusted result is returned to **`cli`**
   for display and/or written to **`artifacts`** (ID + safe summary). It is **not** fed back
   into the orchestrator as instructions.
6. For the file write, **`orchestrator`** builds a second `JobSpec` under the **privileged**
   profile (tool `fs_write`, no web egress), and **`policy`** requires **confirmation**
   before it runs. Same `agent-runner`, different profile + grant.

Same generic runtime, two different runtime compositions — no `WebSearchAgent`, no
`FileWriterAgent`.

## Where the principle generalizes (and where it stops)

Apply "functional unit, not job" to:
- **Tools** — defined by capability (`fs_write`), not by which agent calls them.
- **Models** — one `ModelProvider` interface; Ollama vs cloud is an implementation, and the
  tool-calling fallback is a wrapping adapter, not a special agent.
- **Transport / audit / artifacts / secrets / sandbox / net** — all interface-first, with
  swappable backends.
- **Profiles & policy** — data, composed at runtime.

Deliberate exceptions (kept as distinct code because they *are* distinct mechanisms, not
jobs):
- The **`orchestrator`** is singular and privileged-by-design (the trusted core); it is not
  "just another agent instance."
- The **`agent-runner`** is a single implementation precisely *so that* jobs never fork the
  code.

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
/orchestrator  # host service: routing, lifecycle, composition
/agent-runner  # the single generic in-sandbox process
/cli           # user interface
/config        # profiles + grants (DATA: the only place tiers are named)
```

## Open for later discussion

- Implementation language (affects footprint/perf per the vision — e.g. a compiled core).
- Exact `SecurityProfile` schema and how strictly `policy` lints it (e.g. static assertion
  that "untrusted ⇒ no secrets, no direct egress").
- `Tool` execution contract: how a tool declares its egress/permission needs so `net` and
  `policy` can enforce them automatically.
- Whether `orchestrator` and `agent-runner` share a message schema library or version it.
- How profiles are signed/pinned so they can't be tampered with at rest.
