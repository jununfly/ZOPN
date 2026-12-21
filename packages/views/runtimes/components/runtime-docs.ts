import {
  docsLocalePrefix,
  isTraditionalChinese,
} from "../../common/docs-locale";

export function daemonRuntimesDocsHref(language?: string): string {
  return `https://zopn.ai/docs${docsLocalePrefix(language)}/daemon-runtimes`;
}

export function customRuntimeDocsHref(language?: string): string {
  const base = daemonRuntimesDocsHref(language);
  if (isTraditionalChinese(language)) {
    return `${base}#${encodeURIComponent("自定義執行時配置")}`;
  }
  if (language?.startsWith("zh")) {
    return `${base}#${encodeURIComponent("自定义运行时配置")}`;
  }
  return `${base}#custom-runtime-profiles`;
}
