// Docs-site path prefix for a UI language. English docs are prefix-less;
// every other docs locale lives under `/docs/<lang>/`.
export function docsLocalePrefix(language?: string): string {
  // Check Traditional before the generic `zh` match, which would otherwise
  // send zh-Hant readers to the Simplified docs.
  if (isTraditionalChinese(language)) return "/zh-Hant";
  if (language?.startsWith("zh")) return "/zh";
  return "";
}

export function isTraditionalChinese(language?: string): boolean {
  return language?.toLowerCase().startsWith("zh-hant") ?? false;
}
