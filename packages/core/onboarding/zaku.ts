import type { Agent, ChatSession } from "../types";

/**
 * Mirrors `service.ZakuSystemKey` on the server. Zaku is identified by this
 * key and never by display name — the name is owner-editable, so a rename
 * would otherwise make the workspace look like it has no Zaku.
 */
export const ZAKU_SYSTEM_KEY = "zaku";

export function isZakuAgent(agent: Pick<Agent, "system_key">): boolean {
  return agent.system_key === ZAKU_SYSTEM_KEY;
}

/**
 * Whether the workspace may archive this agent. Mirrors the server's archive
 * guard: Zaku is the one product-defined agent with a lifecycle of its own.
 */
export function isArchivableAgent(agent: Pick<Agent, "system_key">): boolean {
  return !agent.system_key || isZakuAgent(agent);
}

/**
 * Whether the workspace still needs a Zaku provisioned.
 *
 * Deliberately "no Zaku" rather than "no agents at all": the recovery
 * entrypoint on the Runtimes page used the latter, so creating any ordinary
 * agent first hid the only surface that can mint a Zaku — and the generic
 * agent endpoint cannot, since it accepts neither `kind` nor `system_key`.
 */
export function workspaceNeedsZaku(agents: Pick<Agent, "system_key">[]): boolean {
  return !agents.some(isZakuAgent);
}

/**
 * Whether *this member* still needs the "Start with Zaku" entrypoint.
 *
 * Not the same question as `workspaceNeedsZaku`, and gating the entrypoint on
 * that one was a trap: bootstrapping is three server steps — provision the
 * agent, open the member's session, enqueue the opening turn — and the last
 * two can fail after the agent has committed. The agent's own `agent:created`
 * broadcast then invalidates the agent list, so the card unmounted (taking its
 * open dialog with it) the instant the *first* step succeeded, and never came
 * back on reload, because the agent is durable and the rest was not. The
 * member was left with a Zaku they could not start.
 *
 * Every step is idempotent, so the honest condition is "has this member
 * actually ended up with a Zaku conversation that has been kicked off" — and
 * re-running the flow from here is always safe.
 */
export function memberNeedsZakuSetup(
  agents: (Pick<Agent, "id" | "system_key"> & { archived_at?: string | null })[],
  sessions: Pick<ChatSession, "agent_id" | "last_message">[],
): boolean {
  const zaku = agents.find(isZakuAgent);
  if (!zaku) return true;
  // An archived Zaku is the workspace opting out, and the server refuses to
  // provision past her.
  if (zaku.archived_at) return false;

  // Sessions are per member, so this is the caller's own conversation.
  const session = sessions.find((s) => s.agent_id === zaku.id);
  if (!session) return true;

  // The opening turn is stored as a real (hidden) message, so an empty
  // conversation means the kickoff never landed.
  return !session.last_message;
}
