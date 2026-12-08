// @vitest-environment node
import { describe, expect, it } from "vitest";
import { isLiveRoute, siteRoutes } from "@/features/landing/site/sitemap";
import sitemap from "./sitemap";

describe("sitemap.xml", () => {
  const entries = sitemap();
  const urls = entries.map((entry) => entry.url);

  it("lists every released marketing route, including /download", () => {
    const live = siteRoutes().filter(isLiveRoute);
    expect(urls).toEqual(live.map((route) => (route === "/" ? "https://www.zopn.ai" : `https://www.zopn.ai${route}`)));
    expect(urls).toContain("https://www.zopn.ai/download");
    expect(urls).not.toContain("https://www.zopn.ai/usecases");
  });

  it("dates only the pages that change with each release", () => {
    const dated = entries.filter((entry) => entry.lastModified).map((entry) => entry.url);
    expect(dated).toEqual(["https://www.zopn.ai", "https://www.zopn.ai/changelog"]);
  });

  it("declares every language version", () => {
    const download = entries.find((entry) => entry.url.endsWith("/download"));
    expect(download?.alternates?.languages).toMatchObject({
      en: "https://www.zopn.ai/download",
      "zh-Hans": "https://www.zopn.ai/zh/download",
      "x-default": "https://www.zopn.ai/download",
    });
  });
});
