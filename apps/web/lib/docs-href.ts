import type { SupportedLocale } from "@zopn/core/i18n";

export function docsHrefForLocale(locale: SupportedLocale): string {
  if (locale === "zh-Hans") return "/docs/zh";
  if (locale === "zh-Hant") return "/docs/zh-Hant";
  return "/docs";
}
