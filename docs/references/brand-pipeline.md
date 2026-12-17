---
doc-kind: reference
authority: primary
authority-id: ref.brand-pipeline
model-elements: [entity.brand-pipeline, attr.brand-single-source, rule.glyphs-cover-word, rule.brand-sync-drift-clean]
---

# Brand pipeline

How the Zopn brand assets are produced and what invariant keeps the app from crashing.

## Single source of truth

`packages/ui/lib/zopn-brand.ts` defines the letterform `glyphs` map and `buildWordmark()`.
Everything else — favicon SVG, `logo-light/dark.svg`, `zopn-logo.tsx`, `cmd_auth.go` copies,
and all bitmap rasters (desktop icon PNG/ICO/ICNS, PWA/app-store icons, `opengraph-image.png`,
README `.gif`) — is generated from it by `scripts/brand/sync.mjs` (text copies) and
`pnpm generate:brand` (`scripts/brand/generate.mjs`, renders + oxipng).

Text-copy sync has a drift check: `node scripts/brand/sync.mjs --check` must be clean before commit.

## Invariant: glyphs must cover every letter in `word`

`buildWordmark()` runs at **module load** (`zopn-brand.ts` module evaluation), so a missing
glyph is not a rendering bug — it is a crash of every page importing `zopn-icon.tsx`
(symptom: `undefined is not iterable` from the `const [w, d, star] = glyphs[word[k]!]!`
destructure). Renaming the wordmark (`word = "zopn"`) without drawing the new letters
(`z/o/p/n`) crashed the whole app at SSR. `buildWordmark` now throws an explicit
"missing glyph" error, but the rule stands: **change `word` only together with its glyphs.**

Current letterforms follow the existing construction grammar (t=16 stroke, r=23 radius,
x-height=76, ascender=30; `p` descends 30 as the ascender's mirror; the 8-point star rides
the `p` stem at the old i-dot height). `zopn-wordmark.tsx` derives the write-on star timing
from `letters.length`, not a fixed letter count.

## Regenerating assets

```sh
pnpm generate:brand   # text sync + bitmap render + oxipng; needs Chrome for Testing, oxipng, Pillow, iconutil
```

Assets are git-tracked; review with `git diff`. Bitmaps are cosmetic (desktop icon, OG card,
README animation) — an app builds and serves fine with stale rasters, but regenerate after
any glyph change.
