# Process summary

- destination: dev-only 测试账号机制（test0~9 + 硬件白名单 + 清库复选框）
- is_complete: True

## Tasks

| id | name | status | completed_at |
| --- | --- | --- | --- |
| 0 | 后端: tag骨架+白名单embed+seed | 已完成 | 2026-12-15 21:26:00 |
| 1 | 后端: dev登录端点+路由tag接线 | 已完成 | 2026-12-15 21:26:12 |
| 2 | 后端: 清库reset(a)(b)(c) | 已完成 | 2026-12-15 21:26:12 |
| 3 | 前端: dev面板+device key+复选框 | 已完成 | 2026-12-15 21:26:12 |
| 4 | i18n: 9 locale auth.json | 已完成 | 2026-12-15 21:26:12 |
| 5 | 构建: Makefile/CI tag接线 | 已完成 | 2026-12-15 21:26:12 |
| 6 | 文档: PRD增补+帮助文档+map登记 | 已完成 | 2026-12-15 21:26:12 |
| 7 | 验证: 无tag构建+全量测试 | 已完成 | 2026-12-15 21:26:12 |

## Cross-plan blocks (§3.6 F2 商图边)

| edge_id | from (kind#id @ plan) | to (kind#id @ plan) |
| --- | --- | --- |
| 0 | ticket#0 @ 0 | ticket#2 @ 0 |
| 1 | ticket#1 @ 0 | ticket#2 @ 0 |
| 2 | ticket#0 @ 0 | ticket#3 @ 0 |
| 3 | ticket#2 @ 0 | ticket#4 @ 0 |
| 4 | ticket#3 @ 0 | ticket#4 @ 0 |
| 5 | ticket#2 @ 0 | ticket#5 @ 1 |
| 6 | ticket#3 @ 0 | ticket#5 @ 1 |
| 7 | ticket#5 @ 1 | ticket#6 @ 1 |
| 8 | ticket#5 @ 1 | ticket#7 @ 1 |
| 9 | ticket#6 @ 1 | ticket#7 @ 1 |
| 10 | ticket#5 @ 1 | ticket#8 @ 2 |
| 11 | ticket#5 @ 1 | ticket#9 @ 2 |
| 12 | ticket#5 @ 1 | ticket#10 @ 2 |
| 13 | ticket#8 @ 2 | ticket#11 @ 2 |
| 14 | ticket#9 @ 2 | ticket#11 @ 2 |
| 15 | ticket#10 @ 2 | ticket#11 @ 2 |
| 16 | ticket#7 @ 1 | ticket#12 @ 3 |
| 17 | ticket#12 @ 3 | ticket#13 @ 3 |
| 18 | ticket#12 @ 3 | ticket#14 @ 3 |
| 19 | ticket#13 @ 3 | ticket#15 @ 3 |
| 20 | ticket#14 @ 3 | ticket#15 @ 3 |
| 21 | ticket#16 @ 4 | ticket#15 @ 3 |
| 22 | ticket#0 @ 0 | ticket#17 @ 5 |
| 23 | ticket#17 @ 5 | ticket#18 @ 5 |
| 24 | ticket#4 @ 0 | ticket#24 @ 7 |
| 25 | ticket#7 @ 1 | ticket#25 @ 7 |
| 26 | ticket#11 @ 2 | ticket#25 @ 7 |
| 27 | ticket#15 @ 3 | ticket#26 @ 7 |
| 28 | ticket#18 @ 5 | ticket#25 @ 7 |

## Finding multi-membership (§3.4)

| finding_id | plans | status |
| --- | --- | --- |
| 0 | - | 已完成 |
| 1 | - | 已完成 |
| 2 | - | 已完成 |

## Ticket materialization (§7 Q1 derived_from_finding + parent_id + §2 ref)

| ticket_id | ref | derived_from_finding | parent_id | task_id | status |
| --- | --- | --- | --- | --- | --- |
| 0 | 创建 //go:build zopntest 文件骨架 (devtest_*.go) | - | - | 0 | 已完成 |
| 1 | testallowlist.yaml 模板 (device_id→[username] 一对多) | - | - | 0 | 已完成 |
| 2 | devtest_allowlist.go: go:embed + yaml解析 + 校验 + loadDevTestAllowlist() | - | - | 0 | 已完成 |
| 3 | devtest_seed.go: ensureDevTestAccounts 幂等 seed test0~9 + owner workspace | - | - | 0 | 已完成 |
| 4 | seed 单测 (-tags zopntest go test) | - | - | 0 | 已完成 |
| 5 | devtest_handler.go: DevTestLogin (密码比对+白名单+会话签发) | - | - | 1 | 已完成 |
| 6 | devtest_routes.go: registerDevTestRoutes + router tag文件接线 | - | - | 1 | 已完成 |
| 7 | 路由集成测: POST /auth/dev-test-login 端到端 | - | - | 1 | 已完成 |
| 8 | reset(a): 删test0~9业务数据+恢复workspace (复用DeleteWorkspace级联) | - | - | 2 | 已完成 |
| 9 | reset(b): 作废zopn_/mat_/mdt_ token + 清PAT/DaemonToken/Membership缓存 | - | - | 2 | 已完成 |
| 10 | reset(c): 删除user行+新UUID重建(同email)+清cookie | - | - | 2 | 已完成 |
| 11 | reset级联单测: 旧JWT→401, 缓存失效, workspace恢复seed态 | - | - | 2 | 已完成 |
| 12 | login-page.tsx: NODE_ENV==='development' / import.meta.env.DEV 门控测试面板 | - | - | 3 | 已完成 |
| 13 | device key: localStorage['zopn_device_key'] UUID 首启生成/读取 | - | - | 3 | 已完成 |
| 14 | 复选框+POST调用: 勾选clear_test_data→POST body带flag | - | - | 3 | 已完成 |
| 15 | 正式构建验证: NODE_ENV=production 产物不含面板 | - | - | 3 | 已完成 |
| 16 | 9 locale auth.json 补 dev_test.* key (标题/用户名/密码/复选框/错误) | - | - | 4 | 已完成 |
| 17 | Makefile:208 dev go run 加 -tags zopntest | - | - | 5 | 已完成 |
| 18 | Makefile: go test 加 -tags zopntest (devtest相关测试) | - | - | 5 | 已完成 |
| 19 | Makefile:368 release go build 保持不带tag (确认无改动) | - | - | 5 | 已完成 |
| 20 | CI: release/publish pipeline 确认无 zopntest / NODE_ENV=production | - | - | 5 | 已完成 |
| 21 | PRD增补: docs/prd/account-and-login.md 新节 Dev-only test accounts | - | - | 6 | 已完成 |
| 22 | 帮助文档: docs/references/dev-test-accounts.md (运行原理/device key/开发者操作) | - | - | 6 | 已完成 |
| 23 | docs/README.md map登记 ref.dev-test-accounts | - | - | 6 | 已完成 |
| 24 | 无tag go build通过 (devtest symbol不存在) | - | - | 7 | 已完成 |
| 25 | 有tag go test -tags zopntest 全绿 | - | - | 7 | 已完成 |
| 26 | 前端: locale parity测试 + prod build tree-shake grep | - | - | 7 | 已完成 |

## Finding derivation (§3.5 形态② finding→finding / 形态③ finding→task)

| source_finding | target_kind | target_id |
| --- | --- | --- |

## Guardrail findings / 护栏型发现 (§3.5 — promote to durable decision record)

| finding_id | status | md_path |
| --- | --- | --- |
