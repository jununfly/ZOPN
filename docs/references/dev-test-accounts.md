---
doc-kind: reference
authority: primary
authority-id: ref.dev-test-accounts
model-elements: [entity.dev-test-accounts, attr.devtest-device-allowlist, attr.devtest-device-key-per-surface, attr.devtest-reset-cascade, rule.devtest-compile-time-strip]
---

# Dev-only test accounts

A development/test build of Zopn can seed ten fixed accounts — `test0 … test9`,
all with the password `test` — behind a device allowlist, so testers and CI on a
shared non-production box can sign in without an email inbox and reset their
footprint without touching real users. The whole mechanism is **physically absent
from release artifacts**: there is no runtime flag to forget to flip, because the
code is not compiled into the shipped server and not bundled into the shipped
client.

This page is the single home for the mechanism and its day-to-day usage. The
product requirement and its place in the credential model live in the
[account & login PRD](../prds/account-and-login.md) (`prd.account-and-login`,
§4.5, R14); that PRD is the intent this page implements.

---

## Usage

### 0. What you need

A **dev/test build** — the server started with the `zopntest` tag and the
web/desktop app in development mode. There is nothing to enable in a production
build: the endpoint, the seed, and the login panel are simply not there (see
[Why it is stripped from releases](#why-it-is-stripped-from-releases)). Start the
server with `make api-dev` (or `make start` / `make up`, which run the tagged
build via `DEV_GO_TAGS`).

### 1. Sign in

| Surface | Where you sign in | What you type |
| --- | --- | --- |
| **Web** | the login page (`/login`) shows a **test-account panel** in dev builds | username `test0`…`test9`, password `test` |
| **Desktop** | its `zopn://` deep link opens the **same web login page in an external browser** | same as Web (the panel runs in that browser) |
| **CLI / daemon** | you do **not** type credentials in the CLI — sign in through the browser panel once, then `zopn login` reuses the session and mints a `zopn_` PAT over the existing loopback flow | — |

If the panel is not showing, you are not on a dev build (or `NODE_ENV` is not
`development`). Confirm with `GET /health` on the API — a tagged build reports the
dev commit, and the route `POST /auth/dev-test-login` answers instead of `404`.

### 2. Credentials

- Usernames `test0` … `test9`, each backed by email `test{N}@zopn.test`.
- The password is the literal constant **`test`** for all ten. It is compared in
  memory and **never stored or hashed** — the production account model stays
  passwordless.
- Seeding is automatic on a tagged server start; each account already owns a
  `test` workspace with its issue-status catalog, so a fresh sign-in lands in a
  usable space. (Details: [Accounts and seeding](#accounts-and-seeding).)

### 3. Get your device onto the box (allowlist)

Test login is gated by a **device allowlist**: the device id your client presents
must be mapped to the username you request, or the server returns `403`. The
device id differs by surface — there is no real hardware fingerprint
([Device identity, per surface](#device-identity-per-surface)):

1. **Read your device id.**
   - Web / Desktop: `localStorage.getItem("zopn_device_key")` in the browser's
     devtools console. If it is `null`, the panel generates it on first sign-in
     attempt — try once (a `403` is expected before your id is on the list), then
     read it again.
   - CLI / daemon: the file `~/.zopn/daemon.id`.
2. **Add it to the active allowlist** as `device_id: [test0, …]`. Which file is
   active depends on whether `ZOPN_TEST_ALLOWLIST` is set — see
   [Choosing which allowlist is active](#choosing-which-allowlist-is-active).
3. **Restart the server.** With a disk-loaded allowlist that is just a restart
   (`make down C=api && make up C=api`); with the embedded template it is a
   rebuild, which the same command does.

Validation is fail-fast: an unknown account name, an empty device id, or an empty
username list makes the tagged build **panic at init** rather than silently grant
nothing — fix the file.

### 4. Reset test data

The dev login page has a **"Clear previous test data"** checkbox. When checked,
the server resets **all ten** accounts back to their seeded state *before* issuing
the new session — deletes their business data, revokes their tokens/caches, and
recreates them under a fresh user id so old JWTs stop working. The reset is scoped
strictly to `*@zopn.test` and never touches other users on a shared box. (Cascade
detail: [The "clear test data" reset](#the-clear-test-data-reset).)

A full-database wipe is still `make db-reset`; the checkbox only resets `test0..9`.

### 5. Long-term shared test box (recommended setup)

If this machine stays a test box, do these so device churn does not require a
recompile and ids stay stable:

- **Load the allowlist from disk.** Put `ZOPN_TEST_ALLOWLIST=/abs/path/allowlist.yaml`
  in the box's env file (`.env` / `.env.worktree`). The active list becomes that
  file, kept **out of git** as per-box config; adding/rotating a tester is then a
  restart, not a rebuild.
- **Pin browser device ids.** On a browser you use repeatedly, set a chosen UUID
  once so clearing site data does not change it:
  ```js
  localStorage.setItem("zopn_device_key", "<a-uuid-you-choose>")
  ```
  Put that same UUID in the allowlist.
- **Keep the box isolated.** The allowlist is a *convenience* gate, not a security
  boundary — never expose a `-tags zopntest` box to the public internet or treat
  it as production.

---

## Reference — how it works

### Why it is stripped from releases

Two independent compile-time gates, one per side:

- **Server** — every devtest symbol lives in files marked `//go:build zopntest`
  (`server/internal/handler/devtest.go`, `devtest_allowlist.go`, `devtest_seed.go`,
  `devtest_handler.go`, `devtest_reset.go`, and `server/cmd/server/devtest_routes.go`).
  A release build (`go build ./cmd/server`, and the `build` Make target /
  `Dockerfile`) omits the tag, so these files are not compiled, the
  `/auth/dev-test-login` route is never registered (its no-op sibling
  `devtest_routes_nodev.go` is used instead), and the embedded allowlist is not in
  the binary. A `go tool nm` over a release server binary shows zero devtest
  symbols.
- **Client** — the login page renders the test panel only under an inlined
  `process.env.NODE_ENV === "development"` guard
  (`packages/views/auth/login-page.tsx` importing `devtest-login.tsx`). Both the
  Next/webpack (web) and Vite/electron (desktop) build fold that to `false` in a
  production build, so the branch and the panel module are dead-code-eliminated.

There is a defense-in-depth runtime check too: `DevTestLogin` returns `404` unless
`APP_ENV` is a dev/test value (`server/internal/auth/env.go` `IsDevEnv`). That
second gate exists only in case a `-tags zopntest` binary is accidentally pointed at
a deployment; the tag is the real guarantee.

### How it works (dev build)

`POST /auth/dev-test-login` (registered only under the tag) is a self-contained
sign-in branch that never touches the passwordless email-code model:

1. Reject if not a dev/test `APP_ENV` (runtime fallback).
2. Require the username to be one of `test0..9`.
3. Compare the submitted password against the compile-time constant `test`
   (`subtle.ConstantTimeCompare`); the password is **never stored** or hashed.
4. Check the active allowlist: the request's device id must be mapped to that
   username (`devTestDeviceAllowed`; disk file via `ZOPN_TEST_ALLOWLIST`, else the
   embedded `testallowlist.yaml` template).
5. Resolve the account; if the box has not been seeded yet, seed it lazily.
6. Issue the same session the production `VerifyCode` path issues: an HS256 JWT in
   the `zopn_auth` HttpOnly cookie plus the CSRF cookie (and CloudFront cookies
   when configured). Everything downstream — web app, desktop `zopn://` deep link,
   and CLI loopback→`zopn_` PAT — then behaves identically.

There is no CSRF token requirement: like `SendCode`/`VerifyCode` the endpoint runs
before any session cookie exists, so it sits in the unauthenticated quadrant; the
real gates are the tag, the dev env, the constant password, and the device
allowlist.

### Accounts and seeding

Accounts are keyed by email `test{N}@zopn.test` — a non-routable RFC-2606 reserved
domain that isolates them from real users and lets the reset sweep target them by
email suffix. At startup (tag-gated) `ensureDevTestAccounts` idempotently creates
each account and one `owner` workspace with its issue-status catalog, so signing in
drops the tester into a usable space instead of the create-workspace flow. Seeding
deliberately bypasses `findOrCreateUser`'s signup gates, because a shared test box
may run `ALLOW_SIGNUP=false` or an email allowlist and these accounts are fixed
scaffolding, not signups.

### Device identity, per surface

The allowlist constrains a *device*, so the device id must be something stable per
machine/browser at the moment sign-in happens. There is **no real hardware
fingerprint** in Zopn, and the identifier differs by surface by design — it is a
convenience gate, not a security boundary.

| Surface | Device id | Where it comes from | Notes |
| --- | --- | --- | --- |
| **Web** | a UUID in `localStorage["zopn_device_key"]` | minted on first use by `getOrCreateDeviceKey()` (`packages/views/auth/devtest-login.tsx`) | weak: cleared with site data / not shared across browsers or profiles; can be pinned (see Usage §5) |
| **Desktop** | the same browser `localStorage` UUID | desktop opens the web login in an external browser via `zopn://`, so the sign-in runs in a browser context | the renderer's `daemon_id` is **not** available at login time (the daemon may not have started yet), which is why desktop uses the browser key, not `daemon_id` |
| **CLI / daemon** | `daemon_id` | persisted at `~/.zopn/daemon.id` (`server/internal/daemon/identity.go`) | stable per machine until reinstall; the CLI itself does not type a username/password — it reuses the browser sign-in and receives a `zopn_` PAT over the existing loopback flow |

### Choosing which allowlist is active

Two sources, resolved once at startup in `loadDevTestAllowlist`
(`server/internal/handler/devtest_allowlist.go`):

| Condition | Active allowlist | Restart cost |
| --- | --- | --- |
| `ZOPN_TEST_ALLOWLIST=/path/file.yaml` set | that **on-disk file** (fully replaces the template, no merge) | edit file → restart the api process (no recompile) |
| `ZOPN_TEST_ALLOWLIST` unset/blank | the **embedded** `testallowlist.yaml` template | edit template → rebuild + restart (`go:embed`) |

- **Set-but-unreadable path is a hard error** (the dev server panics at init and
  refuses to start). It deliberately does *not* fall back to the template — an
  operator who pointed at a path expects exactly that list, and silently loading a
  different checked-in one is worse than an obvious crash.
- **Long-lived shared test box** → prefer the disk file: point `ZOPN_TEST_ALLOWLIST`
  at a path (e.g. `server/dev-test-allowlist.local.yaml`, kept out of git), and adding
  or rotating a tester's device is a restart, not a rebuild. Because the loader is
  tag-gated, this changes only *where the data comes from* — a release build still
  contains neither the loader nor any path read.
- **A fixed roster, or you want the binary self-contained/reproducible** → keep the
  template (`go:embed`) and commit the box's *stable* device ids (pin browser ids
  first, per Usage §5).

The allowlist format is `device_id: [username, …]`. It is validated at load — an
unknown test account, an empty device id, or an empty username list panics the tag
build at init (the same fail-fast style as `reserved_slugs`), so a malformed file is
caught immediately rather than silently granting nothing.

### The "clear test data" reset

The reset (Usage §4) does three things per account:

- **Business data** — deletes every workspace the account touches via
  `DeleteWorkspace` (a full-cascade CTE covering issues, comments, agents, chat,
  VCS, channel and label rows), then re-seeds a fresh empty workspace.
- **Credentials** — deletes `zopn_` PATs, `mat_` task tokens, and `mdt_` daemon
  tokens, and after commit drops them from the Redis caches
  (`PATCache` / `DaemonTokenCache` / `MembershipCache`).
- **Sessions** — deletes the `user` row and recreates the account under a **new
  user id** (email unchanged), so any outstanding stateless JWT (whose `sub` is the
  old id) resolves to nothing and the auth middleware refuses it. Because the schema
  has non-cascade foreign keys into `"user"`, the reset first releases them
  (`agent`/`agent_runtime`/`skill`/`workspace_invitation` SET NULL, or delete the
  `workspace_invitation`/`lark_installation` row) before the row is removed.

Choosing the new-id approach is the only way to revoke a live JWT *mid-life* without
introducing a server-side session table (which Zopn deliberately does not have —
see the PRD §5.1 / §10 trade-off). The cost is that a test account's user id changes
on each reset; its email does not.

### Developer notes (build & test)

- Run a dev server **with** the mechanism: `make api-dev` (or `make server` /
  `make start`) — these add `-tags zopntest` via `DEV_GO_TAGS`
  (`make api-dev DEV_GO_TAGS=` runs without it).
- Run the tests: the devtest files are `//go:build zopntest`, so the default
  `make test` / `scripts/test-go.sh` (release code path, untagged) does not touch
  them. Use the dedicated tagged run — `make test-devtest`, or directly:
  `cd server && go test -tags zopntest -run 'DevTest' ./internal/handler ./cmd/server`.
  CI runs the same command as its own step (`.github/workflows/ci.yml`,
  "Test dev-only test accounts"), mirroring how the repo isolates the
  `agentintegration` suite.
- The release `build` target, `Dockerfile`, and CI release/publish steps never pass
  the tag, and frontend packaging builds set `NODE_ENV=production`.

## Boundaries (out of scope)

- No real hardware fingerprint (IOPlatformUUID, serial, MAC) is read anywhere.
- No password is stored; the production account model stays passwordless.
- No server-side session store or refresh token is added.
- The CLI gets no separate username/password auth path; it inherits the browser
  sign-in's session and mints a PAT as usual.
- Full DB reset remains `make db-reset`; the checkbox resets only `test0..9`.
- The device allowlist is a convenience gate on a shared non-production box, not a
  security boundary; never expose a `-tags zopntest` build to untrusted networks.
