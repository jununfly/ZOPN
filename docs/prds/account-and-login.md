---
doc-kind: prd
authority: primary
authority-id: prd.account-and-login
model-elements: [entity.credential-model, attr.credential-taxonomy, attr.signup-vs-signin-control, rule.machine-attribution, rule.account-deletion-irreversible]
---

# Account & login — product design

> Product- and engineering-facing design record for the account, sign-in, and
> credential model of Zopn. It captures the intended behavior and the rationale
> behind it; the operator-facing configuration and the user how-to live on the
> public docs site (`auth-setup`, `auth-tokens`, `delete-account`,
> `members-roles`, `workspaces`) and are referenced here rather than duplicated.
> Where this page sits in the technical structure: [architecture overview](../architecture/ta-overview.md).
>
> Claims below describe **implemented** behavior read from the code and the
> published product docs unless explicitly tagged *target*, *inference*, or
> *unknown*. Tracking issues are cited only by key (`ZOPN-…`).

## 1. Problem and goals

Zopn is a task platform where people and AI coding agents collaborate as
teammates on the same issues. That single sentence drives the whole identity
model: a credential is not just "is this a user," it is **"is this a person, or
a machine acting on behalf of a person."** Consequential and irreversible
actions — billing, deleting a workspace or account, minting tokens, granting
access — must be attributable to a human who is accountable for them.

Goals:

- **G1 — frictionless human sign-in** across Web, Desktop, and Mobile, with no
  password to set, store, rotate, or recover.
- **G2 — a durable, revocable machine credential** for the CLI, the daemon, and
  scripts, held by a person and revocable from anywhere.
- **G3 — a strictly scoped, short-lived credential per agent run**, so an agent
  acting on your behalf cannot exceed your access, survive its own run, or be
  mistaken for you on sensitive operations.
- **G4 — the workspace as the isolation boundary**, with a clear role ladder and
  seat/plan accounting.
- **G5 — operator control on self-hosted instances** over both who may create an
  account and who may use the instance at all.
- **G6 — reversibility by default**, except account deletion, which is explicit,
  blocker-checked, and permanent.

Non-goals for this surface today: passwords, SSO beyond Google, MFA / 2FA,
directory sync, and admin-driven account suspension (see §10).

## 2. Users and their jobs

| Persona | Primary job this design serves |
| --- | --- |
| Human member | Sign in on any device, land in their workspaces, do and review work. |
| Workspace `owner` / `admin` | Invite the right people, set roles, control settings and billing. |
| Invitee | Create an account *by way of* accepting an invitation, even on a locked-down instance. |
| Guest | Read and comment on the specific projects shared to them, nothing more. |
| CLI / daemon operator | Authenticate a headless machine and a runtime that runs agent tasks. |
| Agent run (machine) | Act with the least privilege needed for one task, for one run, then stop. |

## 3. Identity model

- An **account is rooted at an email address** and has **no password**. The user
  record carries display name, avatar, a pinned UI language (validated against a
  fixed locale list), an optional pinned IANA timezone, a free-text
  `profile_description` (≤ 2000 runes, `ZOPN-2406`), the onboarding questionnaire,
  and "What's new" / star-prompt bookkeeping. See `UserResponse` and
  `userToResponse` in `server/internal/handler/auth.go`.
- **Email is the identity key.** Both the verification-code flow and Google
  sign-in resolve or create the user by a lowercased email
  (`findOrCreateUser`, `auth.go:240-277`). When an account is deleted its email
  is rewritten to `deleted-<id>@deleted.invalid`, freeing the real address to
  sign up again as a brand-new empty account.
- **A workspace is the top-level isolation boundary.** One account may belong to
  many workspaces; switching workspaces moves no data. The creator of a workspace
  automatically becomes its `owner`.
- **Roles**: `owner`, `admin`, `member`, `guest`. The capability matrix is owned
  by `members-roles` on the docs site; the durable code facts are in
  `server/pkg/db/queries/member.sql` (a role this build does not recognize is
  treated as *no membership*; an `owner` cannot remove the last owner; guests take
  no member slot and vice versa).
- **Seats and plans** are two cooperating systems: *entitlements* are generic
  numeric ceilings (members, `guest_count`, storage) fetched from Zopn Cloud and
  **fail open** when unavailable/expired, while *seat capacity* is a paid
  human-seat ledger reconciled with Cloud over an outbox worker
  (`server/internal/entitlement`, `server/internal/seatcapacity`).

## 4. Sign-in behavior

### 4.1 Email verification code (default)

UX (`packages/views/auth/login-page.tsx`): enter email → receive a 6-digit code →
auto-submit on the sixth digit; a resend control with a 60-second cooldown; a
"back" escape; and a distinct notice when the session ended because the server
rejected the credential (`sessionExpired`) versus the account not being allowed
(`accessNotAllowed`).

Rules (implemented, `auth.go` `SendCode` / `VerifyCode`):

- At most **one code per 60 seconds per email**; requesting a new code
  invalidates prior unused ones.
- Code **TTL is 10 minutes**; up to **5 attempts per code**.
- **10 consecutive failures across codes locks the email for 15 minutes**, so
  minting fresh codes cannot bypass the per-code ceiling. A failed guess when no
  live code exists does **not** count toward the lockout (otherwise knowing an
  address could lock its owner out).
- Codes are stored as **HMAC-SHA256 digests bound to the email**, not plaintext.
- A fixed development code (`ZOPN_DEV_VERIFICATION_CODE`) is honored **only in
  non-production** environments.

*Why passwordless:* no password store, rotation, breach surface, or recovery
support burden; possession of the email inbox is the single factor. The matching
trade-off (§10) is that account takeover reduces to mailbox takeover.

### 4.2 Google OAuth (optional add-on)

Enabled only when `GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET` are set; otherwise the
button is hidden and the endpoint returns a feature-disabled response. The flow
exchanges the authorization code, reads email/name/picture, and keys the account
by email — seeding name and avatar only for a freshly created user or one with no
avatar. It returns distinct actionable error codes for *account disabled*,
*signup prohibited*, *email not allowed*, *Google account without email*, and
*invalid OAuth code* (`auth.go:683-878`). CSRF is protected client-side with a
random OAuth `state` bound to a `sessionStorage` payload
(`packages/views/auth/google-oauth-state.ts`).

### 4.3 Who may sign up vs who may sign in

Two independent controls, deliberately kept separate:

- **Signup restriction** decides only whether a *new* account may be created,
  evaluated in this order (`checkSignupAllowed`, `auth.go:308-349`): existing
  users always pass → `ALLOWED_EMAILS` exact match → `ALLOWED_EMAIL_DOMAINS`
  match → unrestricted when `ALLOW_SIGNUP=true` and both lists empty → **a live,
  pending, unexpired workspace invitation is an implicit per-email allowance** →
  otherwise reject. A pending invitation therefore lets an invitee sign up even
  on `ALLOW_SIGNUP=false`, and is re-checked at account creation (including the
  Google path).
- **Instance access allowlist** (`ACCESS_ALLOWED_EMAILS`) is stricter: it gates
  *sign-in and every authenticated request* — browser sessions, PATs, daemon
  tokens, and agent task tokens alike — returning `403 access_not_allowed`,
  refusing WebSocket handshakes, and ending already-open web/desktop sessions.
  It supports exact addresses and `*@domain` wildcards (not subdomains); a
  malformed entry stops the server from starting; invitations **do not** bypass
  it (`server/internal/auth/access_allowlist.go`).
- On top of both, an **emergency denylist** of user IDs / emails (`auth/temporary_disabled_users.go`)
  and the **account-deleted** state (`auth/account_state.go`) block access
  immediately. Both are checked again on session renewal, so a disabled or deleted
  account cannot extend a live session.
- Self-hosted instances additionally gate workspace creation with
  `WORKSPACE_CREATION_ALLOWED_EMAILS`.

### 4.4 First run after sign-in

Workspace identity is route-driven. After verification the client seeds the
workspace list: a user with zero workspaces is sent to the create-workspace path,
otherwise into their first workspace. See §7 for the onboarding flow proper.

### 4.5 Dev-only test accounts (development builds only)

A shared, non-production test box can seed ten fixed accounts `test0 … test9`, each
with the single password `test`, so testers and CI can enter a workspace without an
email inbox. This branch is **compiled out of every release artifact**: the server
code lives behind the `//go:build zopntest` tag (`server/internal/handler/devtest_*.go`,
`server/cmd/server/devtest_routes.go`), so a plain `go build ./cmd/server` contains
no test-account code and registers no route; the login-page panel is gated on the
inlined `process.env.NODE_ENV === "development"` and is dead-code-eliminated from
the production web and desktop bundles.

Behavior (dev/test builds):

- **Sign-in** is a separate username+password branch (`POST /auth/dev-test-login`),
  not the passwordless email-code flow and not the production credential model. The
  `test` password is a compile-time constant compared in the handler only — never
  stored. A successful test login issues the **same** HS256 `zopn_auth` session as
  `VerifyCode`, so web, desktop deep-link, and CLI→PAT behave identically afterward.
- **Accounts** are keyed `test{N}@zopn.test` (RFC-2606 reserved domain, isolated
  from real users) and are seeded idempotently at startup, each with an `owner`
  workspace and its status catalog so sign-in lands in a usable space. Seeding
  bypasses the signup allowlist gates because these are fixed scaffolding, not
  signups.
- **Device allowlist**: a repo-committed, embedded YAML (`testallowlist.yaml`) maps
  `device_id → [usernames]` one-to-many. The **server** enforces that the login's
  device id may use the requested username (a client-side check would be trivially
  bypassable and would leak into the shipped artifact). The device id is a weak
  convenience identifier by design — a browser `localStorage` UUID for web/desktop,
  the `daemon_id` for the CLI. It is not a security boundary.
- **Clear test data**: a checkbox on the login page resets **all ten** accounts back
  to their seeded state at login — deleting each account's workspaces and business
  data, revoking its PAT/`mat_`/`mdt_` tokens and dropping their cache entries, and
  deleting/recreating the account under a **new user id** so outstanding stateless
  JWTs no longer resolve. See the full mechanism in
  [Dev-only test accounts](../references/dev-test-accounts.md) (`ref.dev-test-accounts`).

It changes none of §1–§8: the production model stays passwordless, and no test
account or endpoint exists in a release build.

## 5. Credentials and sessions

The product exposes four credential kinds, each shaped to a different trust
level. Only the first two are something a user directly manages.

| Credential | Held by | Scope | Lifetime | Renewal / revocation |
| --- | --- | --- | --- | --- |
| **Browser session** (`zopn_auth` cookie) | Web / Desktop renderer | one logged-in account | 30 days idle (`AUTH_TOKEN_TTL`, min 60s) | slides automatically; "logout" clears cookies |
| **Personal access token** `zopn_` | CLI / daemon / scripts | full account access | 30 / 90 / 365 days, or never (90 preset) | auto-renews at ≤ 7 days → +90; revoked in Settings → API Token |
| **Agent task token** `mat_` | one agent run | one `(user, workspace, agent, task)` | ≤ 24 hours | auto; dies when the run reaches a terminal state |
| **Daemon token** `mdt_` | internal daemon flows | one `(workspace, daemon, owner)` | expiring | created/swept by the server; never user-authored |

### 5.1 Browser session

- Signed as an **HS256 JWT** with claims `sub`, `email`, `name`, `exp`, `iat`,
  and a per-login `sid` (`server/internal/auth/jwt.go`, `session.go`). Delivered
  in an `HttpOnly` cookie `zopn_auth` (`SameSite=Strict`, `Secure` from the
  frontend origin scheme) plus a readable CSRF cookie.
- **Sliding, stateless renewal (`ZOPN-7436`)**: once remaining life drops below
  `TTL/2`, the next authenticated request re-signs the token with a fresh `exp`,
  copying identity claims — **no session row, no refresh token, no DB read**.
  The idle guarantee is therefore one-sided: a session survives *at least*
  `TTL/2` of idleness, not a full `TTL` after the last use. The `sid` is stable
  across renewals, so re-issuing the cookie does not invalidate CSRF tokens other
  tabs are already holding.
- **Trade-off (explicit in code):** statelessness buys simplicity and gives up
  mid-life revocation. Logout clears the cookie; the token itself stays valid
  until `exp`. Real revocation requires server-side sessions and is tracked as a
  gap (§10). A `zopn_` PAT or a `mat_`/`mdt_` token can **never** be exchanged for
  an interactive session.
- CSRF (`ValidateCSRF`) is enforced **only for cookie-sourced auth on unsafe
  methods**; `Authorization: Bearer` requests are exempt. An expired-but-validly
  signed cookie must yield `401` (ends the session) and never a misleading `403`.

### 5.2 Personal access token (`zopn_`)

Represents "your account, from a terminal." Created under **Settings → API
Token**; the full value is shown exactly once and only its SHA-256 hash and first
12 characters are kept. Auto-renews in place when ≤ 7 days remain, extending by
90 days. Revoking it invalidates it everywhere, including any machine that saved
it. Validated through a Redis cache using the same "SETNX fill + revoked-marker"
invalidation pattern so a pre-revoke read cannot re-cache a stale token; a dead
Redis degrades to DB rather than failing auth. A machine credential may not create
or renew a PAT, because a PAT can outlive the confirming session.

### 5.3 Agent task token (`mat_`) — the heart of human-vs-machine

When a daemon claims a run, the server mints a **single-purpose** `mat_` token
bound to the specific `(agent, task, workspace, user)`, valid at most 24 hours,
and the daemon **injects it into the AI tool in place of the owner's PAT
(`ZOPN-2600`)**. It authenticates only while the task is live. Consequences that
the product guarantees:

- **Least privilege**: a run acts at the *lowest* workspace role among the runtime
  owner, the agent owner, the triggering member, and the accountable member;
  originator-less runs (system / autopilot with no recorded creator) are capped at
  `member`.
- **Attribution**: agent requests are recorded as agent actions, not as the human.
- **Hard refusal of human-only actions**: a middleware guard plus per-handler
  backstops reject `mat_`/`mdt_` on PAT creation, billing, workspace create/delete,
  plugins, connected apps, agent secret/permission fields, deletes, and account
  deletion, with the message "only a person signed in to Zopn can do this…".
- **Workspace binding**: a `mat_` token is pinned to its workspace in three
  enforcement layers, so a run cannot target another workspace's resources.

### 5.4 Anti-forgery at the boundary

`Auth` and `DaemonAuth` middleware **strip** client-supplied `X-Actor-Source`,
`X-Agent-ID`, `X-Task-ID` (and `X-User-ID` for daemons) and re-stamp them only
from the verified credential. The middleware header-strip, not the application
`resolveActor` helper, is the security boundary.

## 6. Per-surface sign-in experience

- **Web** — an App Router `(auth)/login` screen and an `/auth/callback` route
  (Google and CLI handoff). Session lives in cookies; the workspace landing is
  computed from the seeded workspace list.
- **Desktop** — opens the web login **externally** and receives the token back
  through a `zopn://auth/callback` deep link, accepted only while a login is
  pending (`apps/desktop/src/main/auth-deep-link.ts`). Tokens stay in the main
  process; renderers exchange only the resolved user id, so `AuthSessionCoordinator`
  enforces **one account per app** — a logout or account switch closes every other
  window. Signing in on Desktop can then auto-connect the computer as a runtime
  via the bundled/downloaded CLI (`cli-bootstrap.ts`).
- **Mobile** — an independent client with its own API surface: same email-code
  sign-in (`(auth)/login`, `(auth)/verify`), but the bearer token is kept in the
  **Keychain** (`expo-secure-store`) with its own sliding-renewal and session-epoch
  handling (`apps/mobile/data/session-renewal.ts`, `secure-storage.ts`).
- **CLI** — `zopn login` opens the browser to an explicit authorize step,
  redirects to a loopback callback (`localhost` / `127.0.0.1` / `[::1]`; private
  RFC-1918 addresses only when `ALLOW_PRIVATE_CLI_CALLBACK=true`), mints a
  90-day `zopn_` PAT, and saves it to `~/.zopn/config.json` or
  `~/.zopn/profiles/<name>/config.json`. Headless machines use
  `zopn login --token` to paste a PAT created on the web. The daemon connects with
  the same PAT. `zopn auth logout` removes only the locally saved token; it does
  not revoke the PAT server-side.

**Session precedence during CLI authorization**: when a browser is already signed
in, the login page prefers the cookie session, then falls back to a
`localStorage` token, and always shows an explicit confirmation naming the
callback host before handing any token to the CLI.

## 7. Onboarding

Onboarding turns a fresh account into one that has seen the product's value. It
is gated by a single `onboarded_at` timestamp that flips exactly once and
idempotently, with the client's chosen exit recorded only as an analytics
dimension (`server/internal/handler/onboarding.go`):

- Completion paths: **full**, **runtime skipped**, **cloud waitlist**,
  **skip (existing user)**, **invite accept**.
- The first-run helper is the built-in agent **Zaku**. Its opening reply is
  **product-written, not generated by a live agent run** (`ZOPN-5827`) — four fixed
  beats (what Zopn is, who Zaku is, what happens next, the bridge to the starter
  cards) rendered without a cold start or model round-trip. The (≤ 3-question)
  questionnaire is not used to vary that greeting; it rides into the member's
  first real turn.
- Connecting a computer: **Desktop** can connect the current machine after
  sign-in; on the **web** the user runs two commands from a dialog to add the
  machine (or chooses the cloud path).

## 8. Account lifecycle

- **Update profile**: name, avatar, language (whitelist-validated), timezone
  (IANA-validated), `profile_description` (rune-counted cap). `GetMe` returns
  them; unknown/absent values fall back safely per the API-compatibility rules.
- **Delete account** (`server/internal/handler/account_deletion.go`,
  `server/pkg/db/queries/account_deletion.sql`) — available on Web and Desktop:
  - **Human-session only**: refuses `mat_` *and* `zopn_`, because those outlive the
    confirming session.
  - **Irreversible, no waiting period**, surfaced honestly: the only self-delete
    path, blocked by a *resolve-first* screen listing every blocker (sole `owner`
    of a workspace with other members; any renewing subscription; an unresolved
    subscription check) and the sole-member workspaces that will go with it.
  - **Soft delete = tombstone**: personal fields cleared, email freed to allow
    re-signup, user id retained as author, content shown as "Deleted user."
  - **Cascade**: pending invitations revoked; personal, task, and daemon tokens
    dropped and cached-credentials invalidated; cloud agent connections stopped;
    personal data and avatar attachment cleaned up; the deletion is orchestrated
    by a lease-based `account_deletion` job with per-step advance/retry/park.
  - After completion the user is back on the sign-in page and a confirmation
    email is sent.

## 9. Requirements and acceptance

| ID | Requirement | State | Evidence |
| --- | --- | --- | --- |
| R1 | Sign in with email + 6-digit code; no password | implemented | `auth.go` `SendCode`/`VerifyCode`; `login-page.tsx` |
| R2 | Rate-limit codes (1/60s), cap attempts (5/code, 10→15m lock), hash at rest | implemented | `auth.go`; `auth/verification_code.go` |
| R3 | Optional Google sign-in keyed by email | implemented | `auth.go` `GoogleLogin`; `google-oauth-state.ts` |
| R4 | Signup gates vs instance-allowlist are separate; invitation is a signup key | implemented | `auth.go` `checkSignupAllowed`; `auth/access_allowlist.go` |
| R5 | Sliding, stateless session renewal; no forced mid-use logout | implemented | `auth/session.go` (ZOPN-7436) |
| R6 | PAT shown once, hash-only, auto-renews, revocable globally | implemented | `handler/personal_access_token.go`; `auth-tokens.mdx` |
| R7 | Each agent run uses a scoped ≤24h `mat_` token, never the owner PAT | implemented | `middleware/auth.go`; `task_token.sql` (ZOPN-2600) |
| R8 | Human-only actions refuse machine credentials | implemented | `handler/actor_guards.go`; `RequireHumanActor` |
| R9 | Cookie auth requires CSRF on unsafe methods; bearer exempt | implemented | `auth/cookie.go` `ValidateCSRF` |
| R10 | One account per Desktop session; switch closes windows | implemented | `apps/desktop/src/main/auth-session-coordinator.ts` |
| R11 | CLI login via loopback → 90-day PAT in profile config | implemented | `server/cmd/zopn/cmd_login.go`; `auth-tokens.mdx` |
| R12 | Onboarding flips `onboarded_at` once across 5 paths | implemented | `handler/onboarding.go` |
| R13 | Account deletion is human-only, blocker-checked, irreversible, cascading | implemented | `handler/account_deletion.go`; `delete-account.mdx` |
| R14 | Dev-only test accounts (`test0..9`/`test`), device allowlist, clear-data — physically absent from release builds | implemented (dev build) | `handler/devtest_*.go`; `cmd/server/devtest_routes.go`; `packages/views/auth/devtest-login.tsx`; [ref](../references/dev-test-accounts.md) |

## 10. Known gaps, risks, and open questions

- *Target*: **real session revocation** is absent. The stateless JWT design means
  logout only clears the cookie; a leaked token lives until `exp`. A persisted
  server-side session store is the acknowledged fix and is tracked separately.
- *Target*: **account suspension is an emergency denylist hardcoded** in
  `temporary_disabled_users.go` ("remove this once account suspension is
  persisted") — there is no admin-facing suspend/ban capability yet.
- *Trade-off*: **email is the sole human factor**. There is no MFA; a compromised
  mailbox compromises the account. Revisit before enterprise/compliance use.
- *Inference / verify*: **Mobile parity is asserted at the flow level, not proven
  per rule.** The token storage, renewal cadence, and any surface-specific signup
  differences should be confirmed against `apps/mobile` tests before citing mobile
  as equivalent to web/desktop.
- *Risk*: an invitation link exists **only in the email** — there is no in-product
  place to view or copy it, so onboarding via invite depends on email deliverability
  (and codes/invitations fall back to log-only when no mail service is configured).
- *Risk*: **seat capacity and entitlements are two systems**; the docs-site
  release notes show mixed-version/rollout windows where their reconciliation and
  fail-open behavior must be tested together, not separately.
- *Open*: passwords, SSO, and SCIM remain deliberately out of scope — confirm this
  stays true, or which enterprise requirement forces the first exception.

## Related authority

- Technical structure: [architecture overview](../architecture/ta-overview.md).
- Dev-only sign-in scaffolding (this branch, stripped from release):
  [Dev-only test accounts](../references/dev-test-accounts.md) — `authority-id: ref.dev-test-accounts`.
- Durable per-behavior owners linked, not restated here:
  [agent secret encryption](../references/agent-secret-encryption.md) for the
  sealing applied to agent credentials.
- The documentation map binding this page: [docs map](../README.md) — `authority-id: map.docs`.
- Operator/user docs on the public Fumadocs site (`auth-setup`, `auth-tokens`,
  `delete-account`, `members-roles`, `workspaces`, `cloud-quickstart`) are
  product-facing and **not indexed by this map**; they are cited as stable external
  references, not as competing authorities.

## Source map

- `../../server/internal/handler/auth.go`
- `../../server/internal/handler/session.go`
- `../../server/internal/handler/personal_access_token.go`
- `../../server/internal/handler/account_deletion.go`
- `../../server/internal/handler/onboarding.go`
- `../../server/internal/handler/zaku_onboarding_opening.go`
- `../../server/internal/auth/jwt.go`
- `../../server/internal/auth/cookie.go`
- `../../server/internal/auth/session.go`
- `../../server/internal/auth/access_allowlist.go`
- `../../server/internal/auth/temporary_disabled_users.go`
- `../../server/internal/auth/account_state.go`
- `../../server/internal/auth/pat_cache.go`
- `../../server/internal/auth/daemon_token_cache.go`
- `../../server/internal/middleware/auth.go`
- `../../server/internal/middleware/daemon_auth.go`
- `../../server/internal/middleware/workspace.go`
- `../../server/internal/entitlement`
- `../../server/internal/seatcapacity`
- `../../server/pkg/db/queries/member.sql`
- `../../server/pkg/db/queries/invitation.sql`
- `../../server/pkg/db/queries/member_limit.sql`
- `../../server/pkg/db/queries/personal_access_token.sql`
- `../../server/pkg/db/queries/daemon_token.sql`
- `../../server/pkg/db/queries/task_token.sql`
- `../../server/pkg/db/queries/account_deletion.sql`
- `../../server/pkg/db/queries/seat_capacity.sql`
- `../../server/pkg/db/queries/user.sql`
- `../../server/cmd/zopn/cmd_login.go`
- `../../server/cmd/zopn/cmd_auth.go`
- `../../packages/views/auth/login-page.tsx`
- `../../packages/views/auth/google-oauth-state.ts`
- `../../packages/views/auth/devtest-login.tsx`
- `../../packages/core/api/client.ts`
- `../../server/internal/handler/devtest.go`
- `../../server/internal/handler/devtest_allowlist.go`
- `../../server/internal/handler/testallowlist.yaml`
- `../../server/internal/handler/devtest_seed.go`
- `../../server/internal/handler/devtest_handler.go`
- `../../server/internal/handler/devtest_reset.go`
- `../../server/cmd/server/devtest_routes.go`
- `../../Makefile`
- `../../scripts/test-go.sh`
- `../../packages/core/auth`
- `../../packages/core/platform/session-renewal.ts`
- `../../apps/web/app/auth/callback`
- `../../apps/web/features/auth`
- `../../apps/desktop/src/main/auth-session-coordinator.ts`
- `../../apps/desktop/src/main/auth-deep-link.ts`
- `../../apps/desktop/src/main/cli-bootstrap.ts`
- `../../apps/mobile/data/auth-store.ts`
- `../../apps/mobile/data/session-renewal.ts`
- `../../apps/mobile/data/secure-storage.ts`
- `../../apps/docs/content/docs/auth-setup.mdx`
- `../../apps/docs/content/docs/auth-tokens.mdx`
- `../../apps/docs/content/docs/delete-account.mdx`
- `../../apps/docs/content/docs/members-roles.mdx`
- `../../apps/docs/content/docs/workspaces.mdx`
- `../../apps/docs/content/docs/cloud-quickstart.mdx`
