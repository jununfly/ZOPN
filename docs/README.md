---
doc-kind: architecture-map
authority: primary
authority-id: map.docs
---

# Zopn engineering docs — map

Internal reference and design notes for the Zopn system (developer/agent facing).
This is the public Fumadocs site under `apps/docs/content/docs/` — that site is not
indexed here. Each entry binds one `authority-id` to one page; the page is the single
home for that fact.

## Architecture — handbook views

- [Technical architecture overview](architecture/ta-overview.md) — system purpose, exterior boundary, major parts, and reader routing for the whole repository. `authority-id: architecture.overview` · `doc-kind: architecture-overview` · role: primary

## Product requirements — product design records

- [Account & login](prds/account-and-login.md) — identity model, sign-in, credential/session types, onboarding, and account lifecycle across every surface. `authority-id: prd.account-and-login` · `doc-kind: prd` · role: primary

## References — current system behavior

- [Theming](references/theming.md) — theme folder, `manifest.json`, `theme.css`, public variables and stable anchors. `authority-id: ref.theming` · `doc-kind: reference` · role: primary · relations: supports: architecture.overview;
- [Agent secret encryption](references/agent-secret-encryption.md) — AES-256-GCM sealing of agent credentials at rest. `authority-id: ref.agent-secret-encryption` · `doc-kind: reference` · role: primary · relations: supports: architecture.overview;
- [Inbox read protection](references/inbox-read-protection.md) — shared execution budget, deadlines and statement timeouts for inbox reads. `authority-id: ref.inbox-read-protection` · `doc-kind: reference` · role: primary · relations: supports: architecture.overview;
- [Lark inbound media](references/lark-inbound-media.md) — how Lark/Feishu chat turns collect and bind inbound attachments. `authority-id: ref.lark-inbound-media` · `doc-kind: reference` · role: primary · relations: supports: architecture.overview;
- [Lark outbound media](references/lark-outbound-media.md) — delivery, upload limits and fallbacks for outbound Lark attachments. `authority-id: ref.lark-outbound-media` · `doc-kind: reference` · role: primary · relations: supports: architecture.overview;
- [Lark typing cleanup](references/lark-typing-cleanup.md) — registration ledger and terminal sweep of typing reactions. `authority-id: ref.lark-typing-cleanup` · `doc-kind: reference` · role: primary · relations: supports: architecture.overview;
- [Maintenance jobs](references/maintenance-jobs.md) — operator-driven maintenance listener and processors. `authority-id: ref.maintenance-jobs` · `doc-kind: reference` · role: primary · relations: supports: architecture.overview;
- [Brand pipeline](references/brand-pipeline.md) — wordmark source of truth, generate/sync flow, and the glyphs-cover-`word` invariant. `authority-id: ref.brand-pipeline` · `doc-kind: reference` · role: primary · relations: supports: architecture.overview;
- [Built-in agent Zaku](references/builtin-agent-zaku.md) — the per-workspace Chief-of-Staff system agent: identity/provisioning, product-owned prompt layer, onboarding flow, invariants, and where to change it. `authority-id: ref.builtin-agent-zaku` · `doc-kind: reference` · role: primary · relations: supports: architecture.overview;
- [Dev-only test accounts](references/dev-test-accounts.md) — tag-gated `test0..9` mechanism, embedded device allowlist, per-surface device key, clear-data reset, and how it is stripped from release builds. `authority-id: ref.dev-test-accounts` · `doc-kind: reference` · role: primary · relations: derived-from: prd.account-and-login;

## Designs — deliberate design records

- [Four-category issue lifecycle](designs/issue-status-lifecycle-rollout.md) — unstarted/started/done/closed contract and its rollout. `authority-id: design.issue-status-lifecycle` · `doc-kind: design` · role: primary
- [Locale retirement boundaries](designs/locale-retirement-boundaries.md) — supported locale set per surface, frozen non-goals, and which language surfaces stay separate from the UI enum. `authority-id: design.locale-retirement-boundaries` · `doc-kind: design` · role: primary

## Agreements — agent collaboration contracts

- [Issue tracker](agreements/agent-workflow/issue-tracker.md) — GitHub Issues via `gh`; external PRs are not a triage surface. `authority-id: agreement.agent-workflow-issue-tracker` · `doc-kind: agreement` · role: primary
- [Triage labels](agreements/agent-workflow/triage-labels.md) — the five canonical triage roles mapped to tracker label strings. `authority-id: agreement.agent-workflow-triage-labels` · `doc-kind: agreement` · role: primary
- [Documentation entry points](agreements/agent-workflow/domain-docs.md) — how agents enter the documentation system selected by this map. `authority-id: agreement.agent-workflow-domain-docs` · `doc-kind: agreement` · role: primary
