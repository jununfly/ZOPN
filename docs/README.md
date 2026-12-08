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

## References — current system behavior

- [Theming](references/theming.md) — theme folder, `manifest.json`, `theme.css`, public variables and stable anchors. `authority-id: ref.theming` · `doc-kind: reference` · role: primary
- [Agent secret encryption](references/agent-secret-encryption.md) — AES-256-GCM sealing of agent credentials at rest. `authority-id: ref.agent-secret-encryption` · `doc-kind: reference` · role: primary
- [Inbox read protection](references/inbox-read-protection.md) — shared execution budget, deadlines and statement timeouts for inbox reads. `authority-id: ref.inbox-read-protection` · `doc-kind: reference` · role: primary
- [Lark inbound media](references/lark-inbound-media.md) — how Lark/Feishu chat turns collect and bind inbound attachments. `authority-id: ref.lark-inbound-media` · `doc-kind: reference` · role: primary
- [Lark outbound media](references/lark-outbound-media.md) — delivery, upload limits and fallbacks for outbound Lark attachments. `authority-id: ref.lark-outbound-media` · `doc-kind: reference` · role: primary
- [Lark typing cleanup](references/lark-typing-cleanup.md) — registration ledger and terminal sweep of typing reactions. `authority-id: ref.lark-typing-cleanup` · `doc-kind: reference` · role: primary
- [Maintenance jobs](references/maintenance-jobs.md) — operator-driven maintenance listener and processors. `authority-id: ref.maintenance-jobs` · `doc-kind: reference` · role: primary

## Designs — deliberate design records

- [Four-category issue lifecycle](designs/issue-status-lifecycle-rollout.md) — unstarted/started/done/closed contract and its rollout. `authority-id: design.issue-status-lifecycle` · `doc-kind: design` · role: primary
