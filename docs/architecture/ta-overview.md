---
doc-kind: architecture-overview
authority: primary
authority-id: architecture.overview
model-elements: [entity.system-composition, attr.exterior-boundary, attr.major-parts, attr.run-dataflow, rule.overview-routes-not-owns]
---

# Technical architecture overview

## Question

What is the Zopn system made of, where does its boundary sit, and which
major parts and flows should a reader hold in mind before opening any one
subsystem? This page is the handbook's entry view: it orients, it does not
own the detailed rules of any single part.

## Scope

Zopn is a task-management platform where people and AI coding agents
collaborate on issues. A **Run** (product term) is backed by an internal
**task** entity used unchanged across the scheduler, API, and database.
Agents are first-class assignees: the same timeline, assignee picker, and
task lifecycle serve humans and agents together.

This overview covers the repository's implemented architecture — the clients,
the Go service, the execution daemon, the collaboration server, and the shared
frontend packages — and how they connect. Durable behavior of an individual
subsystem lives in its own owner page (see [Related authority](#related-authority))
rather than being restated here.

Statements below describe **implemented behavior** observed in the code unless
explicitly marked as target, inference, or unknown. Product intent is in
[`VISION.md`](../../VISION.md).

## Boundaries

This page is a handbook **overview**: it orients and routes. It does not own the
durable contract of any single subsystem. Detailed ownership stays with the
[`AGENTS.md`](../../AGENTS.md) rule tables and the per-behavior
[references](../README.md#references--current-system-behavior); wherever this
page summarizes such a rule it links the owner instead of restating it.

## System boundary

The **exterior boundary** — what Zopn depends on but does not own:

- **Local AI coding CLIs** run on user/execution machines, not inside the
  service. The daemon launches and supervises them;
  [`server/pkg/agent/`](../../server/pkg/agent) normalizes their differing
  startup, streaming, cancellation, and usage formats behind one provider-adapter
  interface.
- **Model providers and tool servers** (LLM APIs, MCP /
  [Composio](../../server/pkg/composio) integrations) are reached at runtime by
  the agent process, not the API.
- **External chat/version-control platforms** — GitHub, Slack, Lark/Feishu,
  DingTalk, WeCom, WeChat, Telegram — are reached through webhooks and their
  APIs, handled in [`server/internal/integrations/`](../../server/internal/integrations).
- **PostgreSQL** is the source of truth for collaboration and task state.
  **Redis** is optional and used only for cross-instance realtime fan-out,
  caching, and temporary coordination; a single-instance development
  environment falls back to in-process implementations.

The rest of this document is **inside** the boundary: the repo's own code.

This is the internal developer/agent-facing handbook. It deliberately does not
duplicate the public Fumadocs site
[`apps/docs/content/docs/developers/architecture.mdx`](../../apps/docs/content/docs/developers/architecture.mdx);
that site is a separate, product-facing surface not indexed by
[the map](../README.md).

## System at a glance

```text
   Web (Next.js)   Desktop (Electron)   Mobile (Expo/RN)   CLI   Docs (Fumadocs)
          \              |                  |          \        /
           \             |                  |           (browser/renderer)
            +------------+------------------+------------+
                         │  HTTP  +  client WebSocket
                         ▼
                  ┌───────────────┐   SQL (pgx + sqlc)   ┌──────────────┐
                  │   Go service  │◄────────────────────►│  PostgreSQL  │
                  │  server/cmd/  │   source of truth    └──────────────┘
                  │     server    │
                  └──┬─────────┬──┘   Redis relay (optional, multi-instance)
     client push     │         │     daemon wake + RPC
   internal/realtime │         │ internal/daemonws
                     │         ▼
                     │   ┌──────────────┐   local spawn   ┌────────────────────┐
                     │   │  zopn daemon │◄───────────────►│ AI coding CLIs     │
                     │   │  cmd/zopn    │                 │ (Claude/Codex/… )  │
                     │   └──────────────┘                 └────────────────────┘
                     │
   live editing      │   internal/collab  ◄── ticket auth ──►  apps/collab
   (CRDT)            │                                          (Hocuspocus + Yjs)
                     ▼
                  integrations / scheduler / dispatch (GitHub, Slack, Lark, …)
```

## Major parts

| Part | Where | Responsibility |
| --- | --- | --- |
| Go service | [`server/cmd/server`](../../server/cmd/server) | HTTP API, client WebSocket, scheduler, and integration workers. |
| CLI + daemon | [`server/cmd/zopn`](../../server/cmd/zopn) | User-facing CLI and the local daemon that claims tasks and runs agent CLIs. |
| DB tooling | [`server/cmd/migrate`](../../server/cmd/migrate), [`server/cmd/maintenance`](../../server/cmd/maintenance) | Schema migration and operator maintenance jobs. |
| Data access | [`server/pkg/db`](../../server/pkg/db) | Handwritten SQL in `queries/`, sqlc-generated code in `generated/` (never hand-edited). |
| Agent adapters | [`server/pkg/agent`](../../server/pkg/agent) | One adapter per AI coding tool, normalizing launch/stream/cancel/usage. |
| Realtime | [`server/internal/realtime`](../../server/internal/realtime) | Pushes issue/comment/inbox changes to clients; Redis relay for multi-instance. |
| Daemon transport | [`server/internal/daemonws`](../../server/internal/daemonws) | Connects daemons to wake runtimes and carry daemon RPC. |
| Scheduling | [`server/internal/scheduler`](../../server/internal/scheduler) | DB-backed job manager (autopilot, chat/issue wakeup, usage, GC) with UUIDv7 claim. |
| Events | [`server/internal/events`](../../server/internal/events) | In-process domain event bus consumed by service and command listeners. |
| Integrations | [`server/internal/integrations`](../../server/internal/integrations) | GitHub/VCS, Slack, Lark, DingTalk, WeCom, WeChat, Telegram, Composio. |
| Collaboration | [`server/internal/collab`](../../server/internal/collab) + [`apps/collab`](../../apps/collab) | Server↔CRDT bridge and a Hocuspocus/Yjs server for live document editing. |
| Auth & secrets | [`server/internal/auth`](../../server/internal/auth), [`server/internal/agentsecret`](../../server/internal/agentsecret) | Tokens/PATs and AES-256-GCM sealing of agent credentials at rest. |
| Entitlements | [`server/internal/entitlement`](../../server/internal/entitlement), [`server/internal/featureflags`](../../server/internal/featureflags) | Plan/seat gating, quota, and feature flags. |
| Storage | [`server/internal/storage`](../../server/internal/storage) | Local and S3 attachment handling. |

### Frontend monorepo

pnpm workspace + Turbo; the `apps/*` and `packages/*` globs are in
[`pnpm-workspace.yaml`](../../pnpm-workspace.yaml).

- Clients: [`apps/web`](../../apps/web) (Next.js App Router and landing),
  [`apps/desktop`](../../apps/desktop) (Electron — main/preload/renderer; it
  also bootstraps/downloads the `zopn` CLI that the daemon runs),
  [`apps/mobile`](../../apps/mobile) (independent Expo/React Native client),
  [`apps/docs`](../../apps/docs) (public multilingual Fumadocs site),
  [`apps/storybook`](../../apps/storybook).
- Shared packages: [`packages/core`](../../packages/core) (headless API client,
  TanStack Query hooks, Zustand stores, i18n, platform adapters, per-domain
  logic), [`packages/ui`](../../packages/ui) (primitives and design tokens, no
  business logic), [`packages/views`](../../packages/views) (business pages
  shared by Web and Desktop), [`packages/ee`](../../packages/ee)
  (enterprise-gated features), [`packages/plugin-sdk`](../../packages/plugin-sdk)
  (plugin protocol).
- Dependency direction is `views → core + ui`; `core` and `ui` stay independent.
  The full package-boundary contract and its import/storage lint rules are owned
  by the root [`AGENTS.md`](../../AGENTS.md); this page only routes to it.

## Control and data flow — one Run

1. A user assigns an issue, mentions an agent, or an autopilot/automation
   fires; the request passes `middleware → handler → service` in the Go API.
2. The service enqueues a `task` row and wakes the matching runtime — through
   the event bus and, to the daemon, over `internal/daemonws`.
3. The daemon claims the task via the daemon API; the server mints a temporary
   credential bound to that task and agent.
4. The daemon prepares a local directory (worktree/repo cache) and invokes the
   provider adapter in `server/pkg/agent` for the assigned tool.
5. The tool runs locally; the daemon streams progress, messages, and terminal
   status back.
6. The server updates task and issue state, then notifies clients through
   `internal/realtime`.

The database stays the final state: WebSocket reduces latency, but clients
recalibrate by re-querying after any reconnect, and the daemon keeps a polling
fallback so a single dropped wake cannot strand a queued task. Row lock order,
optimistic-patch rules, and the polymorphic (member/agent/squad) assignee are
behavior contracts owned by [`AGENTS.md`](../../AGENTS.md), not repeated here.

## Cross-cutting anchors

- **State model:** TanStack Query owns server data; Zustand owns client state
  (filters, drafts, layout); WebSocket events patch/invalidate Query caches,
  never copy server payloads into stores.
- **Multi-tenancy:** business queries are scoped by `workspace_id`; membership
  gates access and `X-Workspace-ID` selects context without replacing
  authorization.
- **Persistence discipline:** PostgreSQL is truth; migrations under
  [`server/migrations`](../../server/migrations) build indexes with
  `CREATE INDEX CONCURRENTLY` (see `AGENTS.md`), and sqlc regenerates via
  `make sqlc`.
- **Secrets at rest:** agent credentials are sealed with AES-256-GCM — behavior
  owned by [agent secret encryption](../references/agent-secret-encryption.md).
- **Deployment:** self-host via [`docker-compose.selfhost.yml`](../../docker-compose.selfhost.yml)
  and the [`Makefile`](../../Makefile) environment targets (`make up/status/down`);
  the CLI is released through `.goreleaser.yml`; the web app deploys through
  Vercel (`.vercelignore`).

## Reader routing

- This page is the **overview**. Companion handbook views are not yet cut:
  a **layers** view (allowed dependencies) currently lives in the `AGENTS.md`
  package-boundary table; **subsystem** and **flow** pages would be added under
  `docs/architecture/` and linked here and from the map when they exist.
- Per-behavior durable owners linked by the map: [theming](../references/theming.md),
  [agent secret encryption](../references/agent-secret-encryption.md),
  [inbox read protection](../references/inbox-read-protection.md),
  [maintenance jobs](../references/maintenance-jobs.md), the
  [brand pipeline](../references/brand-pipeline.md), and the Lark inbound /
  outbound / typing [references](../README.md#references--current-system-behavior).
- Product narrative: [`VISION.md`](../../VISION.md); feature list:
  [`README.md`](../../README.md). Developer onboarding:
  [`CONTRIBUTING.md`](../../CONTRIBUTING.md) and the public docs site.

## Source map

- `../../server/cmd/server`
- `../../server/cmd/zopn`
- `../../server/cmd/migrate`
- `../../server/cmd/maintenance`
- `../../server/internal/middleware`
- `../../server/internal/handler`
- `../../server/internal/service`
- `../../server/internal/daemon`
- `../../server/internal/daemonws`
- `../../server/internal/realtime`
- `../../server/internal/events`
- `../../server/internal/scheduler`
- `../../server/internal/dispatch`
- `../../server/internal/integrations`
- `../../server/internal/collab`
- `../../server/internal/auth`
- `../../server/internal/agentsecret`
- `../../server/internal/entitlement`
- `../../server/internal/featureflags`
- `../../server/internal/storage`
- `../../server/pkg/agent`
- `../../server/pkg/db`
- `../../server/pkg/composio`
- `../../server/migrations`
- `../../server/go.mod`
- `../../apps/web`
- `../../apps/desktop`
- `../../apps/mobile`
- `../../apps/docs`
- `../../apps/collab`
- `../../apps/storybook`
- `../../packages/core`
- `../../packages/ui`
- `../../packages/views`
- `../../packages/ee`
- `../../packages/plugin-sdk`
- `../../pnpm-workspace.yaml`
- `../../docker-compose.selfhost.yml`
- `../../Makefile`
- `../../AGENTS.md`
- `../../VISION.md`
- `../../apps/docs/content/docs/developers/architecture.mdx`

## Related authority

- The map itself: [documentation map](../README.md) — `authority-id: map.docs`.
- The package-boundary, state, API-compatibility, and database rules this page
  routes to are owned by the root [`AGENTS.md`](../../AGENTS.md), not by any
  handbook page.
- The public Fumadocs architecture page
  [`apps/docs/content/docs/developers/architecture.mdx`](../../apps/docs/content/docs/developers/architecture.mdx)
  is a product-facing surface outside this map; this overview is the internal
  counterpart and does not bind its authority.
