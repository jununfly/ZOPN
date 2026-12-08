import { describe, expect, it } from "vitest";
import { workspaceUrlHost } from "./workspace-url";

describe("workspaceUrlHost", () => {
  it("returns the host of a full app URL", () => {
    expect(workspaceUrlHost("https://zopn.example.com")).toBe(
      "zopn.example.com",
    );
  });

  it("ignores scheme, path, and trailing slash", () => {
    expect(workspaceUrlHost("https://zopn.example.com/")).toBe(
      "zopn.example.com",
    );
    expect(workspaceUrlHost("http://zopn.example.com/app/onboarding")).toBe(
      "zopn.example.com",
    );
  });

  it("preserves a non-default port", () => {
    expect(workspaceUrlHost("https://my.host:3000")).toBe("my.host:3000");
  });

  it("accepts a bare host without a scheme", () => {
    expect(workspaceUrlHost("zopn.example.com")).toBe("zopn.example.com");
    expect(workspaceUrlHost("zopn.example.com/path")).toBe(
      "zopn.example.com",
    );
  });

  it("falls back to the brand host when no app URL is configured", () => {
    expect(workspaceUrlHost("")).toBe("zopn.ai");
    expect(workspaceUrlHost("   ")).toBe("zopn.ai");
    expect(workspaceUrlHost(null)).toBe("zopn.ai");
    expect(workspaceUrlHost(undefined)).toBe("zopn.ai");
  });
});
