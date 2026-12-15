---
doc-kind: plan
authority: primary
authority-id: plan.dev-test-accounts
---

# 开发方案：dev-only 测试账号机制（test0~9 + 硬件白名单 + 清库复选框）

> 本文是待评审的实现计划（非最终交付物）。设计决策已与用户逐项确认，来源于 zj-grilling 三轮问答。
> 确认后据此写代码；实现完成时删除本文件。

## 0. 背景与目标

参照 `docs/prd/account-and-login.md`，为**共享的非生产测试实例**增加一套只在开发/测试构建里存在的机制：

1. 内置固定测试账号 `test0 … test9`，统一密码 `test`，走一条 **dev-only 用户名+密码登录分支**（不依赖邮箱验证码）。
2. repo 内维护 **device_id ↔ 测试账号** 的一对多白名单，**服务端强制**：只有白名单里的设备能按映射使用对应测试账号。
3. 登录页提供 **「清除以往测试数据」复选框**，勾选并在登录时把 test0~9 **重置回 seed 初始态**。
4. **正式发布物中彻底剥离**该机制（后端编译期不存在，前端构建期被 tree-shake）。

## 1. 已锁定决策（三轮问答结论）

| 项 | 结论 |
| --- | --- |
| 适用范围 | 共享私有测试实例（非生产） |
| 登录方式 | 新增 dev-only 用户名+密码分支，密码常量 `test` 硬编码在 tag 内、不落库（Q2=A） |
| device key 来源 | web/desktop = 浏览器 localStorage 首启生成的 UUID；CLI = `daemon_id`（Q3=C / Q7=A） |
| 强制端 | 服务端比对 repo 白名单（Q4=A） |
| 清库语义 | 勾选并登录时，仅重置 test0~9 回 seed 初始态（Q5=a+d / Q11=i+seed） |
| 支持界面 | Desktop + CLI + Web（Q6=B+C） |
| 剥离方式 | **编译期物理剥离**：后端 `//go:build zopntest`；前端 `NODE_ENV==="development"` / `import.meta.env.DEV`（Q8=A / Q16） |
| 白名单 | repo 内 YAML + `//go:embed`，`device_id -> [允许账号]` 一对多（Q9=a+c+一对多） |
| 账号建档 | `test{N}@zopn.test`，启动即 seed，自动建一个 owner workspace（Q10 全推荐） |
| CLI 认证 | 不新增路径，复用浏览器登录 → 现有 loopback PAT（Q12=A） |
| 级联 | (a) 删业务数据+恢复 workspace；(b) 作废 `zopn_/mat_/mdt_` token + 清 Redis 缓存；(c) **换新 user id 重建测试用户**以真正吊销会话 + 清 cookie（Q13 全做） |
| CSRF | dev 端点在未认证象限，不需 CSRF（Q14=A） |
| i18n | 9 个 locale 全补 key，保持 parity 测试绿（Q15=A） |
| 文档 | ① PRD 增补一节 ② `docs/` 新建开发者帮助文档（含各平台 device key 原理）（Q7 附加） |

**已确认（Q13(c)）**：清库时「删除并以**新 user id** 重建 test 用户」来真正失效旧无状态 JWT（旧 `sub` 解析不到活账户 → 401）。代价：每次清库后 test 账号 user id 会变，email 不变。用户已接受。

## 2. 现状事实（已核实）

- **环境门控**：`server/internal/auth/env.go` `IsDevEnv` 只认 `development/dev/local/test`，其余一律视为生产（fail-closed）。本方案以 **build tag 为主**，运行期再叠一层 `IsDevEnv` 兜底。
- **路由注册**：`server/cmd/server/router.go:1751-1752`
  `r.With(authRL).Post("/auth/send-code", h.SendCode)` / `r.With(authVerifyRL).Post("/auth/verify-code", h.VerifyCode)`。dev 端点加在此处（tag 内）。
- **建档 helper**：`findOrCreateUser`（`server/internal/handler/auth.go:240-277`，按 lowercased email 解析/创建）；workspace 用 `q.CreateWorkspace`（`server/pkg/db/generated/workspace.sql.go`）。
- **token 缓存**：`server/internal/auth/pat_cache.go`、`daemon_token_cache.go`（SETNX fill + revoked-marker 失效）。
- **设备身份**：`daemon_id` 在 `server/internal/daemon/identity.go`（`~/.zopn/daemon.id`，daemon 进程启动时铸）。⚠️ desktop 登录走外部浏览器深链（PRD §6），登录那一刻 daemon_id 通常不存在 → 故 device key 取浏览器 localStorage UUID。
- **go:embed 先例**：`server/internal/handler/reserved_slugs.go:18`（同包 embed JSON）。白名单 YAML 放 handler 包，embed 先例齐全。
- **前端构建门控先例**：`apps/web/components/web-providers.tsx:107`、`apps/desktop/src/renderer/src/App.tsx:638`（`NODE_ENV`/`import.meta.env.DEV`）；布尔构建变量先例 `NEXT_PUBLIC_SITE_PREVIEW === "1"`（`apps/web/features/landing/site/sitemap.ts:128`）。
- **登录 UI**：`packages/views/auth/login-page.tsx`（web+desktop 共用）。i18n 走 `t(($) => $.…)`。
- **locale 列表**：`packages/views/locales/{en,es,fr,ja,ko,pt-BR,ru,zh-Hans,zh-Hant}/auth.json`（9 个）。
- **Makefile**：dev 起服务在 `Makefile:208`（`go run ./cmd/server`），release 在 `Makefile:368`（`go build ./cmd/server`）；`APP_ENV := development` 默认见 `Makefile:32-33`。
- **docs 系统**：`docs/README.md`（`authority-id: map.docs`）用 doc-kind 分区（architecture / prd / references / designs / agreements），每页绑定一个 `authority-id` 且需在 map 中登记，否则触发 navigation-orphan 检查。帮助文档归入 **References** 区。

## 3. 架构总览

```
[dev build: go -tags zopntest]
  server/internal/handler/devtest_*.go        ← 全部 //go:build zopntest
    - allowlist.yaml (go:embed)
    - 启动 seed test0~9 + workspace
    - POST /auth/dev-test-login（router 注册也在 tag 内）
    - 清库 reset（删数据/作废token/清缓存/换id重建用户/清cookie）
  router.go：tag 内 include 一个 registerDevTestRoutes(r, h)

[prod build: go build（无 tag）]
  上述文件不参与编译 → symbol 不存在、路由不注册、YAML 不进产物

[前端：NODE_ENV=production / import.meta.env.PROD]
  login-page.tsx 的测试登录表单 + 复选框被 DEV 门控 → tree-shake 掉
```

## 4. 后端改动清单

### 4.1 白名单数据（tag 内 embed）
- 新增 `server/internal/handler/testallow/allowlist.yaml`（或 handler 包内）：
  ```yaml
  # device_id -> 允许登录的测试账号（用户名，非 email）
  "1f0c…-uuid-desktop-browser": [test0, test1]
  "<daemon_id uuid>": [test2]
  ```
- 解析结构 `map[string][]string` + 反向校验；加载即校验（未知账号名、空列表 → 拒绝启动/记日志）。

### 4.2 seed（`//go:build zopntest`）
- `server/internal/handler/devtest_seed.go`：
  - 常量 `devTestPassword = "test"`、`devTestUsernames = test0..9`、email = `test{N}@zopn.test`。
  - `ensureDevTestAccounts(ctx, pool)`：幂等——对每个不存在者 `findOrCreateUser` 建档并建 owner workspace（复用 `CreateWorkspace` + member 角色 owner）。在 server 启动路径（tag 内 include）调用。

### 4.3 登录端点
- `devtest_handler.go`：`func (h *Handler) DevTestLogin(w, r)`
  - 请求体：`{ username, password, device_key, clear_test_data bool }`
  - 校验顺序：tag 存在（编译期）→ `IsDevEnv`（运行期兜底）→ 密码常量比对 → 白名单命中（`device_key` 允许 `username`）→ 必要时执行 reset → 解析/确认 user → 复用 `VerifyCode` 里的会话签发（HS256 JWT + `zopn_auth` cookie + CSRF cookie）。
  - 无需 CSRF（未认证象限，Q14=A）。
  - 路由：`devtest_routes.go` 暴露 `registerDevTestRoutes(r chi.Router, h *Handler)`，在 `router.go` 里以**同名 tag 文件** `router_devtest.go`（`//go:build zopntest`）调用；无 tag 时提供一个空实现 `router_nodevtest.go`（`//go:build !zopntest`）保证调用点无需 build 分支——或直接在 router.go 用两个 tag 文件切分。实现时择一，保持 router.go 干净。

### 4.4 清库 reset（勾选时，登录事务内）
`devtest_reset.go`：对 test0~9：
- **(a)** 删除其名下业务数据（issue/comment/…）并删除其 workspace → 恢复初始 workspace。
- **(b)** 作废 `zopn_` PAT、`mat_`、`mdt_` token 行 + 调 `pat_cache`/`daemon_token_cache` 失效。
- **(c)** **删除这些 user 行并以新 UUID 重建**（同 email），使旧 JWT `sub` 失效；响应 `Set-Cookie` 清空 `zopn_auth`。
- 幂等 + 事务；仅作用于 `*.@zopn.test` 且属于 test0~9 的记录，**绝不碰其他用户**。

## 5. 前端改动清单

- `packages/views/auth/login-page.tsx`：新增「测试登录」面板（用户名、密码、**清除测试数据复选框**），仅在构建期 dev 门控下渲染：
  - web 宿主：`process.env.NODE_ENV === "development"`
  - desktop 宿主：`import.meta.env.DEV`
  - 通过 props 或共享 helper 传入 `isDevTestEnabled`，避免在库代码里直接读 bundler 变量导致两端不一致（实现时定 helper 位置）。
- device key 生成/读取：`localStorage["zopn_device_key"]`（首启 UUID）；登录请求带上。CLI 侧用 `daemon_id`（daemon 已有，无需 UI）。
- 提交调用 `POST /auth/dev-test-login`（body 含 device_key、clear_test_data），成功后走既有会话落地。
- **正式构建**：上述面板被 DEV 门控 tree-shake，复选框与测试入口不进产物（Q16：前端不加自定义 tag）。

## 6. i18n

- 在 9 个 `auth.json` 补 key（如 `dev_test.*`：标题、用户名、密码、复选框文案、错误）。全 locale 齐全以过 parity 测试（Q15=A）。
- 接受 dev 文本残留在 prod bundle（惰性、无入口触发）。

## 7. 构建接线（Makefile / CI）

- **后端**：仅 dev 目标加 `-tags zopntest`：
  - `Makefile:208` 的 `go run ./cmd/server`
  - 相关 `go test`（含 devtest 单测的目标）
  - release `go build`（`Makefile:368`）**保持不带**。
- **前端**：靠构建 env（`NODE_ENV`/Vite `MODE`），不引入新 tag。
- CI：确认 release/publish 流水线不带 `zopntest`、`NODE_ENV=production`。

## 8. 文档

1. **PRD 增补**：`docs/prd/account-and-login.md` 新增一节「Dev-only test accounts」——机制、白名单模型、device key 分平台、清库语义、剥离方式；§9 需求表加 R14…，§source map 加新文件。
2. **开发者帮助文档**：新增 `docs/references/dev-test-accounts.md`
   - `doc-kind: reference`、`authority-id: ref.dev-test-accounts`
   - 内容：运行原理（tag + embed + dev 端点 + 服务端强制）；各平台 device key 机制（web/desktop=localStorage UUID、CLI=daemon_id，及为何 desktop 登录取不到 daemon_id）；开发者操作（如何带 tag 起 dev、改白名单、复选框清除语义、正式产物为何不含此机制）。
   - 在 `docs/README.md` **References 区**登记该页，避免 orphan 检查。

## 9. 测试策略

- 后端（`-tags zopntest` 下跑）：
  - 白名单命中/不命中、未知账号、空列表。
  - 密码错误 → 拒；`IsDevEnv=false` 时端点即便编译进也拒绝（兜底）。
  - seed 幂等；reset (a)(b)(c)：旧 user id 的 JWT 被 401、token 缓存失效、workspace 恢复。
  - 无 tag 构建：`go test` 确认 devtest symbol 不存在（编译期断言）。
- 前端：locale parity 测试绿；`NODE_ENV=production` 构建产物不含测试登录面板（快照/grep）。
- 回归：`go build`（release 目标）不含该机制。

## 10. 实施顺序（建议分提交）

1. 后端 tag 骨架 + 白名单 embed + seed（+单测）。
2. dev 登录端点 + 路由 tag 接线（+集成测）。
3. reset (a)(b)(c)（+测）。
4. 前端 dev 面板 + device key + 复选框。
5. i18n 9 locale。
6. Makefile/CI tag 接线。
7. 文档（PRD 增补 + help 文档 + map 登记）。
8. 无 tag 构建校验 + 全量 `go test`/前端测试。

## 11. 风险 / 边界

- **web 端 device key 可绕过**（隐私窗口/清 localStorage）——用户已接受（弱约束，符合 Q3=C）。
- 换 id 重建 test 用户：若别处缓存了 test 用户 id（如 agent owner 引用），清库后需由 reset 一并处理其名下级联——实现时确认 test workspace 内 agent/成员的删除路径与 `account_deletion` 级联一致，避免孤儿外键。
- build tag 需覆盖**所有** devtest 引用点（handler、router、seed 调用、main 启动），任一漏加 tag 会导致 release 编译失败或残留——第 10 步用无 tag 构建兜底验证。
- 运行期 `IsDevEnv` 是第二道防线，非替代 tag。

## 12. 明确不做（out of scope）

- 不做真硬件指纹（IOPlatformUUID/序列号）。
- 不引入服务端会话表 / 刷新令牌。
- 不给 CLI 单独实现用户名+密码认证。
- 不改动生产密码体系（系统仍无密码）。
- 整库重置仍归 `make db-reset`，本复选框只重置 test0~9。
