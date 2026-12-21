import { readdirSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { isReservedSlug } from "@zopn/core/paths";
import {
  LANDING_PATH_PREFIXES,
  LANDING_ROUTES,
  landingAlternates,
  landingPathLocale,
  localizeHref,
  splitLandingLocale,
  stripLandingLocale,
} from "./landing-locale-path";

describe("landing locale paths", () => {
  it("lists every route under app/(landing)", () => {
    const dir = join(__dirname, "../app/(landing)");
    const routes = readdirSync(dir, { withFileTypes: true })
      .filter((entry) => entry.isDirectory())
      .map((entry) => entry.name);
    expect([...LANDING_ROUTES].sort()).toEqual(routes.sort());
  });

  it("reserves every prefix as a workspace slug", () => {
    for (const prefix of Object.keys(LANDING_PATH_PREFIXES)) expect(isReservedSlug(prefix)).toBe(true);
  });

  it("splits prefixed marketing URLs", () => {
    expect(splitLandingLocale("/zh")).toEqual({ locale: "zh-Hans", path: "/" });
    expect(splitLandingLocale("/zh/usecases/auto-data-analysis")).toEqual({
      locale: "zh-Hans",
      path: "/usecases/auto-data-analysis",
    });
  });

  it("leaves app and unprefixed URLs alone", () => {
    expect(splitLandingLocale("/download")).toBeNull();
    expect(splitLandingLocale("/zh/issues")).toBeNull();
    expect(splitLandingLocale("/zhong/download")).toBeNull();
    expect(splitLandingLocale("/ko/download")).toBeNull();
    expect(stripLandingLocale("/acme/issues")).toBe("/acme/issues");
    expect(stripLandingLocale("/zh/about")).toBe("/about");
  });

  it("maps locales onto the languages the site has", () => {
    expect(landingPathLocale("zh-Hans")).toBe("zh-Hans");
    expect(landingPathLocale("zh-Hant")).toBe("zh-Hans");
    expect(landingPathLocale("en")).toBe("en");
  });

  it("prefixes marketing links only", () => {
    expect(localizeHref("zh-Hans", "/")).toBe("/zh");
    expect(localizeHref("zh-Hans", "/download?started=mac#top")).toBe("/zh/download?started=mac#top");
    expect(localizeHref("zh-Hant", "/usecases/x")).toBe("/zh/usecases/x");
    expect(localizeHref("zh-Hans", "/login")).toBe("/login");
    expect(localizeHref("zh-Hans", "/docs/zh-Hant")).toBe("/docs/zh-Hant");
    expect(localizeHref("zh-Hans", "https://github.com/jununfly/zopn")).toBe(
      "https://github.com/jununfly/zopn",
    );
    expect(localizeHref("zh-Hans", "/zh/about")).toBe("/zh/about");
    expect(localizeHref("en", "/about")).toBe("/about");
  });

  it("lists every language's URL with English as the default", () => {
    expect(landingAlternates("/", "https://www.zopn.ai")).toEqual({
      en: "https://www.zopn.ai/",
      "zh-Hans": "https://www.zopn.ai/zh",
      "x-default": "https://www.zopn.ai/",
    });
    expect(landingAlternates("/download")).toMatchObject({ "zh-Hans": "/zh/download", "x-default": "/download" });
  });
});
