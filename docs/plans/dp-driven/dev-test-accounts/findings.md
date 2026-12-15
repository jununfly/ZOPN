# Dev-test-accounts: Findings

调研阶段确认的事实与边界，影响实现决策。

---

## finding:0 — Schema 无物理外键（guardrail）

27 处 `references` 匹配全是注释/列名，不存在 `REFERENCES "user"(id)` 形式的 FK 约束。
关联完整性由应用层显式级联维护（见 `account_deletion.go` 逐表 DELETE）。

**结论**：清库 reset 可安全 `DELETE FROM "user" WHERE id = ...` 而不被 FK 阻塞；但须自行
删除该 user 名下所有业务表记录（issue/comment/member/token 等），否则产生孤儿行。

---

## finding:1 — Desktop 登录走外部浏览器，daemon_id 登录时不可用

`apps/desktop` 的登录流程是打开系统浏览器 → 用户在 web 完成认证 → `zopn://` 深链回调。
`daemon_id` 在 daemon 进程启动时铸到 `~/.zopn/daemon.id`（`server/internal/daemon/identity.go`）。
登录表单渲染时 daemon 大概率未启动（首次使用），即使启动也在主进程无法注入到浏览器表单。

**结论**：web/desktop 测试登录的 device key = 浏览器 localStorage 首启 UUID（弱约束）。
CLI 有稳定 daemon_id（daemon 已跑起来才调 `zopn login`）。

---

## finding:2 — go:embed 先例同包可用

`server/internal/handler/reserved_slugs.go:18` 已使用 `//go:embed reserved_slugs.json`。
同包内新增 `testallowlist.yaml` + embed 完全符合既有模式，无需新建子包。

**结论**：白名单 YAML 放 handler 包，`devtest_allowlist.go` 里 embed 加载。
