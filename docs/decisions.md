# Decisions

## ADR-001: Dual Go and Rust implementations (bake-off)

**Status:** Accepted (temporary)

**Context:** We need a secure, local-first agent runtime and are undecided between Go and Rust for quality, ergonomics, and performance.

**Decision:** Implement the same CLI-first MVP surface in both `backend/go-agent` and `backend/rust-agent`, sharing `config/` and (later) `protobuf/`. Converge on one language after both MVPs exist and are measured; then remove the other.

**Alternatives considered:**

- Pick Go or Rust now — rejected; insufficient evidence for this domain (sandbox host, concurrency, footprint).
- Named microservices per role — rejected for day-1; roles are config compositions on one (or few) binaries. See discussion in issue #7 / `CODE_ARCHITECTURE.md`.

**Revisit if:** One implementation clearly wins on latency, isolation hosting, or maintainability after a real MVP; or team constraints force a single stack earlier.

## ADR-002: CLI-first; HTTP and gRPC later

**Status:** Accepted

**Context:** Clients will eventually choose REST or gRPC, but the Sprint 1 MVP is a local CLI trust-boundary slice.

**Decision:** Scaffold CLI hello paths only. Install HTTP + gRPC architecture rules now so adding transports is not a redesign. Keep a minimal `protobuf/agent.v1` placeholder.

**Revisit if:** An early integration partner requires an API before the CLI MVP is proven.

## ADR-003: Config-composed roles, single runner concept

**Status:** Accepted

**Context:** Product roles (chat, orchestrator, workers) must remain clear operationally without forking the codebase per job name.

**Decision:** Roles = security profile + tool grants (+ role policy). One generic runner per language; entrypoint config decides which roles a process becomes (local all-in-one vs distributed subsets). Documented in `CODE_ARCHITECTURE.md`.

**Revisit if:** Control-plane vs worker packaging needs separate deployable artifacts for supply-chain hardening (code not present on untrusted nodes).

## ADR-004: Go MVP uses DevProvider sandbox (in-process)

**Status:** Accepted (MVP / dev)

**Context:** Sprint 1 requires OS-level isolation (microVM/container) per profile, but shipping real Kata/gVisor/Docker backends is a large dependency for the first vertical slice.

**Decision:** Implement `sandbox.DevProvider` in Go that enforces profile tool grants, egress checks, and workspace path rules in-process. Config still declares `isolation = "microvm"` so production backends can swap in without role changes. Audit sink records sandbox start/complete events.

**Alternatives rejected:** Blocking MVP on Docker/Kata integration — delays proving trust-flow and confirmation UX.

**Revisit if:** A concrete isolation runtime is chosen for production; replace DevProvider with a real `SandboxProvider` backend while keeping the same `JobSpec` contract.
