# Secure Agents Project Vision

## Purpose
`secure-agents` is intended to become a secure AI personal assistant that is as useful as a trusted human personal assistant with broad access to a user's digital life, while remaining safe enough to delegate meaningful work.

The long-term goal is an assistant that can act on a user's behalf across local files, documents, APIs, cloud tools, and online accounts, without losing sight of strict security boundaries.

## Product Goal
If a user can safely do something with their computer or accounts, the assistant should eventually be able to do it for them.

Examples of target capabilities:
- Create and edit documents and files
- Read and summarize email
- Draft email on the user's instructions
- Check and manage calendar events
- Interact with cloud documents and productivity tools
- Call APIs to retrieve or update data
- Operate across web applications and user accounts
- Eventually support sensitive account workflows such as finance-related actions, but only under the strictest security model

## Core Requirements
### Must Have
- Security must be the foundation of the system, including resistance to prompt injection and other adversarial input.
- The system must support running with a local LLM on the user's machine.
- The system must be competitive with other AI assistant products in the areas that matter most to this project.

### Nice to Have
- Support configurable cloud LLM providers such as Claude, OpenAI, Grok, and Gemini.

## Competitive Positioning
Being competitive does not mean copying every feature from every assistant product.

It does mean:
- Reviewing strong competitors and open-source projects
- Identifying which capabilities are truly indispensable
- Learning from their context handling, orchestration, and UX decisions
- Prioritizing the subset of features that best serves the security-first vision

## Development Principles
- Build locally first, but keep the architecture useful to others and scalable over time.
- Design for safe delegation, not just chat.
- Treat security and isolation as product features, not implementation details.
- Keep the system focused on trustworthy task execution rather than broad, unsafe autonomy.

## Security-First Architecture
### Security Model
The guiding model is isolation-based, zero-trust security.

Agents that may be exposed to prompt injection or untrusted content must be isolated from sensitive systems and sensitive information. Agents with access to critical systems must not have access to unsafe public inputs such as the web, email, calendar content, or chat services that may contain adversarial instructions.

### High-Level Rules
- Risky agents are isolated from sensitive data and privileged tools.
- Privileged agents are isolated from untrusted public content.
- Communication should flow one way toward riskier agents, not back toward more trusted agents.
- Any exception to this rule requires explicit scrutiny and careful design.
- Public or untrusted content must never become an implicit control channel into orchestration or privileged execution.

## Proposed Agent Roles

Roles are **operational names** for compositions of a **trust / privilege environment** plus
**granted skills/tools** — not separate code classes. One generic runner; chat,
orchestration, untrusted workers, privileged workers, and later roles are declared in
config. See [`CODE_ARCHITECTURE.md`](./CODE_ARCHITECTURE.md).

> Roles are data. The runner is one. Topology is which roles a process is allowed to become.

### 1. Chat Agent
User-facing entry between the user and orchestration.

Composition (conceptually): no-privilege (or near-zero) environment + tools such as
memory read and escalate.

Responsibilities:
- Respond quickly when the request can be handled with conversation and memory alone
- Provide immediate acknowledgment when deeper work is needed
- Escalate non-trivial tasks to the orchestration agent
- Act as a controlled gateway for memory reads and writes

Constraints:
- No privileged tools
- No direct access to sensitive systems
- Memory writes must be tightly controlled to reduce prompt-injection poisoning

Especially important for responsiveness in voice or real-time interactions.

### 2. Orchestration Agent
Receives escalations and coordinates execution.

Composition (conceptually): control-plane role with scheduling / confirmation / routing
skills — not web, email, or file tools. Configured as a role; implemented as trusted
host-side mechanism because it owns lifecycle of other instances.

Responsibilities:
- Evaluate user requests for danger or policy risk
- Ask for confirmation on dangerous or high-impact actions
- Potentially trigger out-of-band warnings or confirmations in the future
- Break requests into smaller tasks
- Route subtasks to the correct isolated roles
- Coordinate completion of safe multi-step workflows

Constraints:
- No direct access to user accounts, files, public web content, or external tools
- Must not accept instructions that originate from untrusted-content agents
- Must not become a bridge for prompt injection from public data into privileged flows

### 3. Untrusted Content Agents
Handle public or potentially adversarial content.

Composition: untrusted / unprivileged environment + narrowly granted tools (e.g. web
fetch). Emergent jobs like “web search” or “email summary” are config + task, not classes.

Examples:
- Web search
- Email reading and summarization
- Calendar content inspection
- Processing text from public sites or other unsafe sources

Constraints:
- No access to sensitive files
- No access to personal accounts beyond the narrow source they are assigned
- No access to APIs that mutate critical state
- No system-setting changes
- No access to financial systems
- No orchestration authority

These agents should be physically unable to touch critical systems.

### 4. Privileged Action Agents
Handle sensitive or high-impact actions.

Composition: privileged environment + tools such as file read/write or trusted APIs; no
public-web / untrusted-content ingestion.

Examples:
- Editing private files
- Accessing protected documents
- Calling sensitive APIs
- Managing cloud accounts
- Operating financial or other critical accounts

Constraints:
- No web search
- No email ingestion
- No calendar ingestion
- No processing of unsafe public text
- No chat-service content ingestion

These agents should only act on trusted user-originated intent and carefully structured task instructions.

### 5. Memory Management Agent
Keep memory useful and bounded over time. Same composition model when introduced.

Possible future responsibilities:
- Prevent context creep
- Maintain a stable working context size
- Tag, rank, or retrieve historical context
- Rebuild active context from longer-term memory when needed

Implementation details are deferred; memory is a security-sensitive subsystem.

### 6. Prompt-Injection Inspection Agent
Zero-privilege composition that inspects untrusted content for prompt injection or other
adversarial patterns before downstream handling.

May later evolve into:
- Prompt-injection detection
- Content risk scoring
- Source flagging or blacklisting
- Shared intelligence about known malicious sources

## Request Flow
### Safe Execution Path
1. The user sends a request to the chat agent.
2. The chat agent decides whether it can answer directly from memory and conversation alone.
3. If yes, it responds immediately.
4. If not, it acknowledges the request and escalates to the orchestration agent.
5. The orchestration agent evaluates risk and determines whether confirmation is needed.
6. The orchestration agent breaks the task into subtasks.
7. Each subtask is delegated only to agents with the minimum required privileges.
8. Results are returned in a way that does not allow unsafe content to control trusted agents.

### Critical Trust Boundary
Results from public-domain or otherwise unsafe agents must not pass back through orchestration in a way that lets them influence orchestration decisions.

Where possible, unsafe-source results should be returned directly to the user-facing layer for display, rather than re-entering trusted control paths.

## Memory Handling for Unsafe Content
When the system needs to "remember" content from unsafe sources, it should not store raw unsafe content directly in memory available to trusted agents.

Preferred approach:
- Store the unsafe content in an isolated file or store with an ID
- Save only the ID plus a safe summary in memory
- The summary should be based on the user's original request, not on the unsafe content itself
- Later, if the user refers to that content naturally, memory can help resolve the request to the stored ID
- A non-privileged agent can then retrieve and process the unsafe content as needed

This preserves usability while reducing the risk of prompt-injection contamination of memory and trusted workflows.

## Important Security Notes
1. Text from unsafe sources must never be given as input to orchestration or to agents with access to vital systems.
2. Return paths matter as much as request paths; unsafe results should bypass trusted control layers where possible.
3. If an unsafe-content agent appears to react to prompt injection, that incident may itself be useful telemetry.
4. Suspicious sources could eventually be logged, flagged, blacklisted, or shared with a broader community, though that idea needs deeper design work.

## Local-First Runtime Direction
The project should run well on the user's local machine, including with local LLMs.

Local model support is a requirement, not an optional extra. Cloud providers should be treated as configurable extensions rather than the core dependency.

The same role composition language should support:
- **Local all-in-one:** entrypoint config stands up chat, orchestration, and workers on one machine
- **Distributed:** each node receives env/config for a subset of roles (privilege + tools), without job-specific service classes

Strong isolation defaults to a fresh microVM (or equivalent) per job on the worker host. Load balancers front APIs and capacity pools, not ephemeral agent VMs. Details in [`CODE_ARCHITECTURE.md`](./CODE_ARCHITECTURE.md).

## Open Questions
- What is the first thin vertical slice that proves the architecture without overreaching?
- What exact trust profiles and tool grants should each role declare?
- What communication protocol should exist between roles?
- How should memory be stored, summarized, indexed, and rebuilt safely?
- What degree of human confirmation should be required for different action classes?
- How should local and cloud models be selected, swapped, or mixed per role?
- How should competitive analysis be structured so it informs priorities without causing scope drift?

## Proposed Near-Term Focus
### Phase 1: Clarify the architecture
- Define trust boundaries and role compositions (profile + tools)
- Define allowed communication paths
- Define privilege profiles and tool access per role
- Define entrypoint config for local vs subset (distributed) deployments

### Phase 2: Build a minimal secure prototype
- User-facing chat role
- Orchestration (control-plane) role
- At least one untrusted-content worker role
- At least one privileged-action worker role
- Safe handoff and result-return rules

### Phase 3: Add memory safely
- Safe memory write rules
- Isolated storage for unsafe-source artifacts
- Retrieval strategy for user-referenced prior content

### Phase 4: Expand capability
- Local file operations
- Email workflows
- Calendar workflows
- Cloud document workflows
- API integrations

### Phase 5: Benchmark and refine
- Compare against strong assistants and agent frameworks
- Improve context handling
- Improve latency, especially for local LLM operation
- Improve reliability and user trust

## Non-Goals for Early Development
- Matching every feature of every competitor
- Giving a single agent broad unrestricted access
- Sacrificing security to make demos easier
- Overbuilding memory or retrieval before core trust boundaries are proven

## Background Notes
Previous experiments with tools such as OpenClaw surfaced two relevant lessons:
- Cost matters when forced onto usage-based cloud APIs
- Local LLM support must be practical, responsive, and reliable enough for day-to-day use

Context management quality remains important. The project should aim to preserve strong context handling while remaining local-first and security-first.
