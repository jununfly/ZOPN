import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderHook } from "@testing-library/react";
import { SUPPORTED_LOCALES } from "@zopn/core/i18n";
import settings from "../locales/zh-Hant/settings.json";
import { useLanguageSwitch } from "./use-language-switch";

const state = vi.hoisted(() => ({
  language: "zh-Hant",
  persist: vi.fn(),
  updateMe: vi.fn(),
}));

vi.mock("../i18n", () => ({
  useT: () => ({
    t: (selector: (resource: typeof settings) => string) => selector(settings),
    i18n: { language: state.language },
  }),
}));

vi.mock("@zopn/core/i18n/react", () => ({
  useLocaleAdapter: () => ({ persist: state.persist }),
}));

vi.mock("@zopn/core/auth", () => ({
  useAuthStore: (selector: (store: { user: null }) => unknown) =>
    selector({ user: null }),
}));

vi.mock("@zopn/core/api", () => ({
  api: { updateMe: state.updateMe },
}));

beforeEach(() => {
  state.language = "zh-Hant";
  vi.clearAllMocks();
});

describe("shared language switch", () => {
  it("offers every supported locale in Settings and the account menu", () => {
    const { result } = renderHook(() => useLanguageSwitch());

    expect(result.current.options.map(({ value }) => value)).toEqual(
      [...SUPPORTED_LOCALES],
    );
    expect(result.current.options.find(({ value }) => value === "zh-Hant")).toEqual({
      value: "zh-Hant",
      label: "繁體中文",
    });
    expect(result.current.options.find(({ value }) => value === "zh-Hans")).toEqual({
      value: "zh-Hans",
      label: "简体中文",
    });
  });

  it.each(["zh-Hant", "zh-Hant-TW", "zh-TW", "zh-HK"])(
    "normalizes %s to zh-Hant and avoids persisting an unchanged language",
    async (language) => {
      state.language = language;
      const { result } = renderHook(() => useLanguageSwitch());

      expect(result.current.currentLocale).toBe("zh-Hant");
      await result.current.changeLanguage("zh-Hant");
      expect(state.persist).not.toHaveBeenCalled();
      expect(state.updateMe).not.toHaveBeenCalled();
    },
  );

  it.each(["zh-Hans", "zh-CN"])(
    "normalizes %s to zh-Hans and avoids persisting an unchanged language",
    async (language) => {
      state.language = language;
      const { result } = renderHook(() => useLanguageSwitch());

      expect(result.current.currentLocale).toBe("zh-Hans");
      await result.current.changeLanguage("zh-Hans");
      expect(state.persist).not.toHaveBeenCalled();
      expect(state.updateMe).not.toHaveBeenCalled();
    },
  );
});
