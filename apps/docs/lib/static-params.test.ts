import { describe, expect, it } from "vitest";
import { docsSlugStaticParams } from "./static-params";

// `source.generateParams()` hands back loosely-typed params (`lang: string`),
// so the inputs here mirror that shape — the `lang` strings are validated and
// narrowed by `docsSlugStaticParams` itself.
type RawParam = { lang: string; slug: string[] };

describe("docsSlugStaticParams", () => {
  it("returns every localized slug page and drops the home param", () => {
    // Each locale's pages come straight from `source.generateParams()`, but
    // only the languages declared in i18n survive `docsSlugStaticParams`.
    // Retired locales (ko/ja/fr/pt-BR) are dropped. The only other transform
    // is dropping the empty-slug home param (rendered by `[lang]/page.tsx`,
    // not the catch-all route).
    const params: RawParam[] = [
      { lang: "en", slug: [] },
      { lang: "en", slug: ["agents"] },
      { lang: "en", slug: ["cli", "reference"] },
      { lang: "zh", slug: ["agents"] },
      { lang: "zh-Hant", slug: ["agents"] },
      { lang: "ko", slug: ["agents"] },
      { lang: "ja", slug: ["cli", "reference"] },
      { lang: "fr", slug: ["agents"] },
      { lang: "pt-BR", slug: ["agents"] },
    ];

    expect(docsSlugStaticParams(params)).toEqual([
      { lang: "en", slug: ["agents"] },
      { lang: "en", slug: ["cli", "reference"] },
      { lang: "zh", slug: ["agents"] },
      { lang: "zh-Hant", slug: ["agents"] },
    ]);
  });

  it("drops unknown languages and de-duplicates repeated params", () => {
    const params: RawParam[] = [
      { lang: "zh", slug: ["agents"] },
      { lang: "zh", slug: ["agents"] },
      { lang: "de", slug: ["agents"] },
    ];

    expect(docsSlugStaticParams(params)).toEqual([
      { lang: "zh", slug: ["agents"] },
    ]);
  });
});
