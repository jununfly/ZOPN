---
doc-kind: design
authority: primary
authority-id: design.locale-retirement-boundaries
model-elements: [entity.locale-retirement, attr.locale-supported-set, attr.locale-independent-surfaces, rule.locale-retire-ui-not-asr, rule.locale-zh-hant-product-only, rule.locale-content-contract-separate]
---

# Locale retirement boundaries (download page + locale下线)

This records the boundary decisions from retiring product UI languages down to
`en / zh-Hans / zh-Hant` and rebuilding the download page. It exists so a later
change can tell **what was deliberately frozen** from what was actually removed,
and so the guardrail findings survive the deletion of the dp-driven process carrier
that produced them.

## Supported set (post-change)

| Surface | Supported locales | Notes |
| --- | --- | --- |
| Product core enum (`SupportedLocale`, desktop/views) | `en`, `zh-Hans`, `zh-Hant` | The root of the ripple; narrowing it cascades to every `Record<SupportedLocale>` consumer |
| Landing / marketing site (`apps/web`) | `en`, `zh-Hans` | `zh-Hant` is **not** a landing language (see G3) |
| Docs site (`apps/docs`) | `en`, `zh`, `zh-Hant` | Docs use its own `Lang` spelling; `zh` here maps to product `zh-Hans` via the locale-link/`asLang` boundary only, never mixed |
| Mobile (`apps/mobile`) | `en`, `zh-Hans`, `zh-Hant` | Already at the target set before the change; survey confirmed no `ja/ko/fr/es/ru/pt-BR` reference to retire |

## Durable rules extracted

- **Retire UI language, never the ASR capability list (G6).** The settings language
  dropdown is driven by the UI selectable set (core `VOICE_LANGUAGES`, desktop
  `voice/index.ts LANGUAGES`); trimming UI languages edits only that. The model
  capability descriptions in `main/voice/catalog.ts` (e.g. SenseVoice `zh/en/ja/ko/yue`)
  describe what the ASR engine physically recognizes and must stay verbatim —
  rewriting them would fabricate capability. If the capability list itself must
  shrink, that guardrail has to be explicitly revoked first.
- **`zh-Hant` is product-only (G3).** Traditional Chinese exists in the product and
  docs surfaces but never enters the landing dictionary or the site language dropdown;
  no `zh-Hant` landing dictionary was introduced.
- **Content/template and backend-contract language is separate from the UI enum.**
  Onboarding templates, the API `language` request field, reserved slugs, and
  harmless runtime `startsWith("ja"/"fr")` branches are content/contract surfaces,
  not `Record<SupportedLocale>` orphan keys. They did not compile-fail and were not
  in the frozen plan, so they were **left untouched** — see "Out of scope" below.

## Frozen non-goals of this change

These were guardrails during the run; they are recorded so the next editor does not
mistake their silence for "already handled".

| Guardrail | What it froze |
| --- | --- |
| G0 | E6 version line, E7 full-platform matrix, Hero two-column structure, CLI block layout |
| G1 | C4 install-command content; the `main` branch address is not pinned to a fixed tag/CDN |
| G2 | `buildFooterGroups` function body and its `sitemap.test.ts` assertions (the footer only stopped calling it) |
| G3 | No new `zh-Hant` landing dictionary |
| G4 | Page bodies/routes for `/about`, `/privacy`, etc.; `sitemap.xml` and `llms.txt` entries — only the footer entry points were cut |
| G5 | `archConfident` detection logic (still used by `use-detected-platform.ts`, `os-detect.ts`) |
| G6 | Desktop voice raw ASR capability list (`voice/catalog.ts`) |

## Out of scope — deferred to a future iteration (needs product/backend input)

Discovered by the final residual scan, kept in place because removing them would
delete real content or change a contract:

- `packages/core/api/client.ts` `language: "en" | "zh" | "ko" | "ja"` — server request
  type; narrowing needs a coordinated backend change.
- Onboarding templates (`mika.ts`, `install-runtime-issue.ts`, `MikaOnboardingLanguage`)
  carry real `ko/ja` bodies. `pickContentLang` already routes `ko/ja` users to `en`,
  so the behavior is correct and the content is dormant, not broken.
- `main/voice/catalog.ts` model capability lists — protected by G6.
- `core/paths/reserved-slugs.ts` `/ko` `/ja` reservations — keeping them is the
  defensive choice; un-reserving is a behavior change.
- `views/layout/panels/team-panel.tsx` `startsWith("ja")` and the webhook event filter's
  `startsWith("fr")` — dead branches after narrowing, harmless; optional micro-cleanup.

## Verification at closeout

Full-repo `pnpm -w typecheck` → 14/14; per-surface suites green (core, web, docs,
desktop, views). Pre-existing failures unrelated to this change (documented in the
retro): desktop `worktree-dev-env` hardcoded `cksum` port assumption, `theme-folder`
fs-watch timing, and three views `theme-*` tests depending on an untracked
`docs/theming.md`.
