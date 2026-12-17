import { describe, expect, it } from "vitest";
import {
  isArchivableAgent,
  isZakuAgent,
  memberNeedsZakuSetup,
  workspaceNeedsZaku,
} from "./zaku";

const zaku = { id: "agent-zaku", system_key: "zaku" };
const other = { id: "agent-other", system_key: undefined };
const kicked = {
  agent_id: "agent-zaku",
  last_message: { content: "…", role: "user" as const, created_at: "2026-01-01" },
};

describe("workspaceNeedsZaku", () => {
  it("is true for an empty workspace", () => {
    expect(workspaceNeedsZaku([])).toBe(true);
  });

  // The regression this guards: the Runtimes recovery card gated on
  // `agents.length === 0`, so creating any ordinary agent first hid the only
  // surface that can mint a Zaku. The generic agent endpoint accepts neither
  // `kind` nor `system_key`, so there was no other way back.
  it("stays true when the workspace has ordinary agents but no Zaku", () => {
    expect(
      workspaceNeedsZaku([{ system_key: undefined }, { system_key: "" }]),
    ).toBe(true);
  });

  it("is false once a Zaku exists", () => {
    expect(workspaceNeedsZaku([{ system_key: "zaku" }])).toBe(false);
    expect(
      workspaceNeedsZaku([{ system_key: undefined }, { system_key: "zaku" }]),
    ).toBe(false);
  });

  // Identity is the system key, never the display name — Zaku is renameable.
  it("does not treat a renamed-to-Zaku ordinary agent as Zaku", () => {
    expect(isZakuAgent({ system_key: undefined })).toBe(false);
    expect(isZakuAgent({ system_key: "agent_builder" })).toBe(false);
  });
});

// Bootstrapping is three server steps and the last two can fail after the
// agent commits. Gating the entrypoint on the agent alone meant the agent's
// own `agent:created` broadcast tore the card down the moment step one
// succeeded — and it never returned, because the agent is durable and the rest
// was not. These cases are exactly the partial states that produced.
describe("memberNeedsZakuSetup", () => {
  it("is true when the workspace has no Zaku at all", () => {
    expect(memberNeedsZakuSetup([other], [])).toBe(true);
  });

  it("stays true when the agent exists but the member has no session", () => {
    expect(memberNeedsZakuSetup([zaku], [])).toBe(true);
  });

  it("stays true when the session exists but the kickoff never landed", () => {
    expect(
      memberNeedsZakuSetup([zaku], [{ agent_id: "agent-zaku", last_message: null }]),
    ).toBe(true);
  });

  // Sessions are per member, so another agent's conversation is not this one.
  it("ignores sessions belonging to other agents", () => {
    expect(
      memberNeedsZakuSetup([zaku], [{ ...kicked, agent_id: "agent-other" }]),
    ).toBe(true);
  });

  it("is false once the member has a kicked-off Zaku conversation", () => {
    expect(memberNeedsZakuSetup([other, zaku], [kicked])).toBe(false);
  });

  // Archiving Zaku opts the workspace out; the server would refuse to
  // provision a second one anyway.
  it("is false when Zaku is archived, even without a session", () => {
    expect(
      memberNeedsZakuSetup([{ ...zaku, archived_at: "2026-11-26T08:00:00Z" }], []),
    ).toBe(false);
  });
});

describe("isArchivableAgent", () => {
  it("allows ordinary agents and Zaku, but not other system agents", () => {
    expect(isArchivableAgent({ system_key: undefined })).toBe(true);
    expect(isArchivableAgent({ system_key: "" })).toBe(true);
    expect(isArchivableAgent({ system_key: "zaku" })).toBe(true);
    expect(isArchivableAgent({ system_key: "agent_builder:abc" })).toBe(false);
  });
});
