# 更新日志

记录每个版本的变化，格式参照 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循[语义化版本](https://semver.org/lang/zh-CN/)。

推送 `v*.*.*` 标签后会自动发布 GitHub Release，发布说明取自本文件里对应版本的那一段，所以打标签前先把改动写在这里。怎么发版本见 [README](README.md#版本与发布)。

## [未发布]

## [v1.1.0] - 2026-12-30

### 新增

- **字典管理**：字典类型和字典项的增删改查，集中维护枚举的显示名称和标签样式，各页面按字典编码取用，改一处全站生效。内置 5 个字典（通用启停、用户状态、菜单类型、操作结果、文章状态）；字典被停用或删掉时页面用写死的文案兜底，不会空掉。取字典数据所有登录用户可用，管理接口需要 `system:dict:list / create / update / delete` 权限码。
  - 已有部署升级：内置字典在下次启动时自动写入；"字典管理"菜单和它的三个按钮权限不会自动出现，要到菜单管理里手动添加（组件路径 `system/dict/index`，权限码 `system:dict:list`）。
- 前端新增 `DictTag` 组件、`useDict` / `useDictOptions` 和字典缓存；`StatusTag` 改为优先取字典，并支持指定字典；`AppPagination` 的 `layout` 和 `page-sizes` 可以配置。
- CI 多跑一步前端 lint（oxlint + ESLint），之前只构建不检查。

### 变更

- 后端冒烟测试增加到 169 项，新增的用例覆盖字典的增删改查、权限和操作日志。
- 依赖更新到最新。直接依赖里动了的是 nacos-sdk-go v2.3.6、x/crypto v0.62、GORM 的 MySQL 驱动 v1.6.1 和只在测试里用的 miniredis v2.41，其余 70 多个是 go-zero 传递进来、跟着一起升的（OpenTelemetry 1.48、Prometheus、etcd client 3.7 等），都是小版本和补丁版本。前端升了 Vite 8.4.6、vue-router 5.7.7、vue-tsc 3.4.5、Prettier 3.10.3、oxlint 1.100。go-zero、gRPC、Protobuf、GORM、Vue、Element Plus 本来就是最新，没有变。升级前后用 `govulncheck` 扫过，项目调用到的代码里没有已知漏洞。
- 配套服务里的 Nacos 镜像从 v3.3.1 升到 v3.3.2。这是 3.3 系列的问题修复版，官方的发布说明里没有数据迁移步骤，改动集中在 AI Registry、MCP 和控制台。

### 修复

- **禁用、删除用户、重置密码之后，旧登录一定会失效。** 之前"把人踢下线"这一步跟着请求的超时走：SQL 慢一次、把整个 RPC 的时限用完，它连 Redis 都还没来得及问就结束了。库里的状态已经改了，被禁用的人手里的 token 却还能用到过期（默认 24 小时）。现在这类"库已经改了之后"才做的 Redis 操作（踢下线、让权限缓存失效）改用自己的超时，失败会重试，不再受调用方超时的影响。
- **操作日志漏记了"撞锁"的请求。** 并发写撞上锁返回的 429，之前被当成"账号锁定之后的登录尝试"一并跳过了，管理员的一次操作没做成却查不到记录。现在只有登录接口的 429 不记，其它照常记下来。
- **某个目录被隐藏之后，每次拉用户信息都多跑 32 条一模一样的 SQL。** 角色绑定的菜单，如果它的上层目录被隐藏了，补齐上级目录的循环每一轮都会把这个目录再查一遍，查不到也不停。现在问过一次没查到就不再问。查出来的菜单和之前完全一样。
- 登录时"加入会话"和"设置过期时间"合并成一次 Redis 往返。之前分两次发，中间进程挂掉会留下一个没有过期时间的会话键，首页的"在线用户"就一直多算一个。
- **前端：角色"分配权限"弹窗的竞态。** 先打开角色 A 的弹窗、关掉、马上打开角色 B 的，如果 A 的请求回来得晚，A 勾选的菜单会套在 B 的树上，一点保存就把 A 的权限写给了 B。现在回来晚的那次响应直接丢弃。

[未发布]: https://github.com/hequan2017/go-micro-services-admin/compare/v1.1.0...HEAD
[v1.1.0]: https://github.com/hequan2017/go-micro-services-admin/compare/v1.0.0...v1.1.0
[v1.0.0]: https://github.com/hequan2017/go-micro-services-admin/compare/1...v1.0.0
