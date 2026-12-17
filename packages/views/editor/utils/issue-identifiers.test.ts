// @vitest-environment node

import { describe, expect, it } from "vitest";
import {
  preprocessIssueIdentifiers,
  isIssueIdentifier,
} from "@zopn/ui/markdown";

/**
 * Pure detector for the Linear-style issue-identifier autolink. Lives in
 * @zopn/ui/markdown (no test runner there), exercised here where views'
 * vitest can reach it.
 */
describe("preprocessIssueIdentifiers", () => {
  it("rewrites a bare identifier into a canonical mention link", () => {
    expect(preprocessIssueIdentifiers("Related to ZOPN-1745")).toBe(
      "Related to [ZOPN-1745](mention://issue/ZOPN-1745)",
    );
  });

  it("rewrites multiple identifiers in one string", () => {
    expect(preprocessIssueIdentifiers("Created TES-1 and ZOPN-2")).toBe(
      "Created [TES-1](mention://issue/TES-1) and [ZOPN-2](mention://issue/ZOPN-2)",
    );
  });

  it("links an identifier at a sentence end (trailing dot + space)", () => {
    expect(preprocessIssueIdentifiers("See ZOPN-1. Done.")).toBe(
      "See [ZOPN-1](mention://issue/ZOPN-1). Done.",
    );
  });

  it("links identifiers wrapped in prose punctuation", () => {
    expect(preprocessIssueIdentifiers("(ZOPN-1) and [ZOPN-2]")).toContain(
      "([ZOPN-1](mention://issue/ZOPN-1))",
    );
  });

  it("skips identifiers inside HTML attributes and anchors", () => {
    const source =
      '<img src="https://host/a.png" alt="ZOPN-1 screenshot"> <a href="#x">ZOPN-2</a> ZOPN-3';
    expect(preprocessIssueIdentifiers(source)).toBe(
      '<img src="https://host/a.png" alt="ZOPN-1 screenshot"> <a href="#x">ZOPN-2</a> [ZOPN-3](mention://issue/ZOPN-3)',
    );
  });

  // --- skip: code -------------------------------------------------------
  it("skips identifiers inside inline code", () => {
    expect(preprocessIssueIdentifiers("use `ZOPN-1` here")).toBe(
      "use `ZOPN-1` here",
    );
  });

  it("skips identifiers inside fenced code blocks", () => {
    const input = "```\nZOPN-1 in code\n```";
    expect(preprocessIssueIdentifiers(input)).toBe(input);
  });

  // --- skip: existing links / mentions ----------------------------------
  it("does not double-process an existing mention link", () => {
    const input = "[ZOPN-1](mention://issue/00000000-0000-0000-0000-000000000001)";
    expect(preprocessIssueIdentifiers(input)).toBe(input);
  });

  it("skips an identifier used as a markdown link label", () => {
    const input = "[ZOPN-1](https://example.com/x)";
    expect(preprocessIssueIdentifiers(input)).toBe(input);
  });

  // --- skip: urls / filenames / paths -----------------------------------
  it("skips an identifier inside a URL", () => {
    const input = "https://example.com/board/ZOPN-1";
    expect(preprocessIssueIdentifiers(input)).toBe(input);
  });

  it("skips a filename token like ABC-123.ts", () => {
    const input = "open ABC-123.ts now";
    expect(preprocessIssueIdentifiers(input)).toBe(input);
  });

  it("skips a path segment like FOO-1/bar", () => {
    const input = "path FOO-1/bar/baz";
    expect(preprocessIssueIdentifiers(input)).toBe(input);
  });

  // --- non-matches ------------------------------------------------------
  it("ignores lowercase tokens", () => {
    const input = "some-word-1 and zopn-1";
    expect(preprocessIssueIdentifiers(input)).toBe(input);
  });

  it("ignores a token embedded in a larger word", () => {
    const input = "XZOPN-1A stays";
    expect(preprocessIssueIdentifiers(input)).toBe(input);
  });

  it("returns input unchanged when no candidates exist", () => {
    const input = "plain text with no identifiers";
    expect(preprocessIssueIdentifiers(input)).toBe(input);
  });
});

describe("isIssueIdentifier", () => {
  it("accepts a bare identifier", () => {
    expect(isIssueIdentifier("ZOPN-1745")).toBe(true);
    expect(isIssueIdentifier("TES-1")).toBe(true);
  });

  it("rejects a UUID (so real mentions are not treated as identifiers)", () => {
    expect(isIssueIdentifier("00000000-0000-0000-0000-000000000001")).toBe(
      false,
    );
  });

  it("rejects lowercase and malformed tokens", () => {
    expect(isIssueIdentifier("zopn-1")).toBe(false);
    expect(isIssueIdentifier("ZOPN-")).toBe(false);
    expect(isIssueIdentifier("ZOPN1")).toBe(false);
  });
});
