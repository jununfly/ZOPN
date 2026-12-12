## packages/ee

Commercial client features. Files here are covered
by [LICENSE](./LICENSE), not by the Zopn License. The server half lives in
`server/ee`.

- **Dependency direction.** This package may import `@zopn/core`, `@zopn/ui`
  and `@zopn/views`; those never import `@zopn/ee`.
- **Attaching.** `packages/views/extensions` defines the slots open-source screens
  render. `registerEE()` fills them; the web and desktop apps call it once at
  startup. Without that call every screen renders as the open-source app.
- **Copy** lives in each feature's `locales/` and is added to the app's i18n
  instance at runtime.

| Feature |
| --- |
| `project-folders` (ZOPN-9390) |
