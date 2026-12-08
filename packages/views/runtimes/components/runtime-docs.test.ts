// @vitest-environment node
import { describe, expect, it } from "vitest";
import {
  customRuntimeDocsHref,
  daemonRuntimesDocsHref,
} from "./runtime-docs";

describe("runtime docs links", () => {
  it.each([
    ["en", "https://zopn.ai/docs/daemon-runtimes"],
    ["zh-Hans", "https://zopn.ai/docs/zh/daemon-runtimes"],
    ["zh-Hant", "https://zopn.ai/docs/zh-Hant/daemon-runtimes"],
    ["ja", "https://zopn.ai/docs/ja/daemon-runtimes"],
    ["ko", "https://zopn.ai/docs/ko/daemon-runtimes"],
    ["fr", "https://zopn.ai/docs/fr/daemon-runtimes"],
  ])("localizes the daemon guide for %s", (language, expected) => {
    expect(daemonRuntimesDocsHref(language)).toBe(expected);
  });

  it("adds the localized custom runtime section", () => {
    expect(customRuntimeDocsHref("zh-Hans")).toBe(
      `https://zopn.ai/docs/zh/daemon-runtimes#${encodeURIComponent("自定义运行时配置")}`,
    );
    expect(customRuntimeDocsHref("zh-Hant")).toBe(
      `https://zopn.ai/docs/zh-Hant/daemon-runtimes#${encodeURIComponent("自定義執行時配置")}`,
    );
    expect(customRuntimeDocsHref("fr")).toBe(
      `https://zopn.ai/docs/fr/daemon-runtimes#${encodeURIComponent("profils-de-runtime-personnalisés")}`,
    );
  });
});
