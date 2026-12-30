# go-micro-services-admin

基于 **Vue 3 + Element Plus + go-zero** 的微服务后台模板：一个 REST 入口、两个 gRPC 服务，用 Nacos 做注册与发现，
自带登录、RBAC（用户 / 角色 / 菜单）、按钮级权限、操作日志、字典管理、个人中心、首页统计、健康检查，和一个可以照着复制的示例业务服务。

克隆下来改几行配置就能跑：建库、建表、种子数据都在服务启动时自动完成。

## 架构

```mermaid
flowchart TB
    subgraph browser[浏览器]
        FE[前端<br/>Vue 3 · Element Plus · Vite]
    end

    subgraph api[API 层]
        API[admin-api :8888<br/>REST · JWT 校验<br/>权限码校验]
    end

    subgraph rpc[RPC 层]
        SYS[system.rpc :9101<br/>登录 · 用户 · 角色 · 菜单 · 操作日志 · 字典]
        EX[example.rpc :9102<br/>示例业务：文章]
    end

    subgraph infra[基础设施]
        REDIS[(Redis :6379<br/>会话 · 权限缓存 · 登录保护)]
        NACOS[(Nacos :8848 / :9848<br/>注册与发现)]
        MYSQL[(MySQL :3306<br/>admin_system<br/>admin_example)]
    end

    FE -->|HTTP /api/v1| API
    API -->|gRPC| SYS
    API -->|gRPC| EX
    API -.订阅实例.- NACOS
    SYS -.注册.- NACOS
    EX -.注册.- NACOS
    API <--> REDIS
    SYS <--> REDIS
    SYS --> MYSQL
    EX --> MYSQL
```

- **前端只和 admin-api 打交道**，不直接访问 RPC 服务和数据库。本地开发时 Vite 把 `/api` 代理到 `127.0.0.1:8888`，没有跨域问题。
- **admin-api 是唯一入口**：校验 JWT 和会话、做接口级权限校验，再通过 gRPC 调用各个业务服务。
- **RPC 服务不暴露给外网**，启动时把自己注册到 Nacos；admin-api 通过 Nacos 发现它们，不写死地址。
- **每个 RPC 服务独占一个数据库**，互不共享表。

一次带权限的请求是这样走的：

```mermaid
sequenceDiagram
    autonumber
    participant C as 浏览器
    participant A as admin-api
    participant R as Redis
    participant S as system.rpc

    C->>A: POST /api/v1/auth/login
    A->>S: Login
    S-->>A: userId
    A->>R: 写入会话
    A-->>C: { token, expiresIn }

    C->>A: GET /api/v1/users
    A->>A: 校验 JWT
    A->>R: 会话是否有效
    A->>R: 读取权限缓存
    A->>A: 校验权限码 system:user:list
    A->>S: UserList（带上调用者）
    S-->>A: 用户列表
    A-->>C: { code: 0, msg: "ok", data }
```

- 请求头里带着 `Authorization: Bearer <token>`。
- 第 8 步在权限缓存里没查到时，回源 `system.rpc` 取该用户的权限码再缓存起来。
- 调用 RPC 服务时，当前用户 ID 会写进 gRPC metadata，下游服务用 `ctxdata` 取用。

登出、重置密码、禁用或删除账号，都是删掉 Redis 里该用户的会话记录，所以 JWT 即使没过期也会立刻失效。

## 技术栈

| 层 | 选型 | 版本 |
| --- | --- | --- |
| 后端框架 | [go-zero](https://go-zero.dev/)（go-zero + goctl） | v1.11.0 |
| RPC | gRPC / Protobuf | grpc v1.86.0 |
| 注册中心 | [Nacos](https://nacos.io/) | 服务端 v3.3.2，客户端 nacos-sdk-go v2.3.6 |
| 数据库 | MySQL + GORM（启动时自动迁移） | MySQL 9.7，gorm v1.31.2 |
| 缓存 | Redis | 8.12 |
| 认证 | JWT（HS256）+ Redis 会话 | golang-jwt v5.4.0 |
| Go | 见 `backend/go.mod` | 1.27.5 |
| 前端 | Vue 3 · Element Plus · Pinia · Vue Router | 3.5 · 2.14 · 4.1 · 5.7 |
| 构建 | Vite · TypeScript · vue-tsc | 8.4 · 6.0 · 3.4 |
| 包管理 | pnpm | 10.x |

## 目录结构

```
go-micro-services-admin/
├── backend/                      # 一个 Go module：github.com/hequan2017/go-micro-services-admin
│   ├── .goctl/                   # goctl 的自定义模板（handler 里把参数错误转成统一的业务错误）
│   ├── common/
│   │   ├── auth/                 # Redis 会话、权限缓存、Authorizer（接口级鉴权）
│   │   ├── ctxdata/              # 在 ctx 里传递当前用户
│   │   ├── database/             # GORM 初始化（自动建库）、分页工具
│   │   ├── errorx/               # 统一错误码；业务码跨 gRPC 传递
│   │   ├── interceptor/          # gRPC 拦截器：透传调用者身份、还原业务错误
│   │   ├── jwtx/                 # JWT 签发与解析
│   │   ├── logmask/              # 日志脱敏（密码、token、带账号的地址）
│   │   ├── middleware/           # Auth 中间件：JWT + Redis 会话
│   │   ├── oplog/                # 操作日志的收集：中间件、参数脱敏、后台攒批发送
│   │   ├── registry/             # Nacos 注册与发现
│   │   └── result/               # 统一响应 {code, msg, data}
│   ├── api/admin/                # REST 入口：admin.api、etc/、internal/{handler,logic,perm,svc,types}
│   └── rpc/
│       ├── system/               # 登录、用户、角色、菜单、操作日志、字典
│       └── example/              # 示例业务服务，新增微服务时照着它复制
├── frontend/                     # Vue 3 单页应用
│   └── src/{api,components,composables,constants,directives,layouts,router,stores,styles,types,utils,views}
├── .github/workflows/           # 推 main 跑测试；推 v* 标签自动发 Release（release.yml）
├── deploy/                      # 部署，见[部署](#部署)
│   ├── docker-compose.yml        # MySQL + Redis + Nacos；带 --profile app 时连应用一起
│   ├── Dockerfile                # 后端三个服务共用的镜像（多阶段构建）
│   ├── Dockerfile.frontend       # 前端镜像（打包 + Nginx）
│   ├── nginx.conf                # 前端的 Nginx 配置，/api 转发给 admin-api
│   ├── config/                   # 应用在容器里加载的配置模板，值从 .env 来
│   └── .env.example
├── scripts/
│   ├── ci-run.sh                 # Actions 里跑检查命令用：失败时把出错的部分贴成注解
│   ├── deploy.sh                 # 服务器上的部署脚本：构建、启动、等就绪、冒烟测试
│   └── smoke.sh                  # 后端冒烟测试
├── CHANGELOG.md                  # 更新日志，Release 的发布说明取自这里
└── README.md
```

每个后端服务的目录都是 goctl 生成的标准结构：`etc/` 放配置，`internal/logic` 写业务，其余基本不用动。

## 快速开始

### 1. 启动配套服务

需要 Docker 和 Docker Compose。

```bash
cd deploy
docker compose up -d
```

全部用默认值就能跑通。想改密码或端口的话，先 `cp .env.example .env` 再改（`.env` 不会提交）。

这个命令只启动配套服务，本地开发的后端用 `go run` 跑。把应用也放进容器是另一回事，走 [deploy.sh](#部署)，不会在这里被带起来。

三个容器都健康之后（`docker compose ps`），初始化 Nacos 的管理员密码。Nacos 3 默认开启鉴权，管理员用户名固定是 `nacos`，密码只在这里设置一次：

```bash
curl -X POST 'http://127.0.0.1:8080/v3/auth/user/admin' -d 'password=你的密码'
```

Nacos 控制台在 <http://127.0.0.1:8080>，用 `nacos` 和上面的密码登录。

### 2. 启动后端

需要 Go（版本以 `backend/go.mod` 为准，较新的 Go 会按它自动下载对应的工具链）。goctl 和 protoc 只在生成代码时用到，直接运行不需要。

```bash
cd backend
go run ./rpc/system  -f rpc/system/etc/system.yaml
go run ./rpc/example -f rpc/example/etc/example.yaml
go run ./api/admin   -f api/admin/etc/admin-api.yaml
```

三个服务默认都连 `127.0.0.1`，MySQL 和 Redis 用的是 `deploy/.env.example` 里的默认密码。**Nacos 的密码是上一步你自己设置的**，所以要改三个配置文件里的 `Nacos.Password`。推荐不改原文件，而是复制成同目录下的 `*.local.yaml` 再改（`*.local.yaml` 已被 git 忽略，不会提交）：

```bash
cp api/admin/etc/admin-api.yaml api/admin/etc/admin-api.local.yaml        # 另外两个服务同理
go run ./api/admin -f api/admin/etc/admin-api.local.yaml
```

配置文件里可以写 `${VAR}`，运行时会读取同名环境变量，生产环境用它注入密码，不把密码落在文件里。

### 3. 启动前端

需要 Node.js `^22.18.0 || >=24.12.0` 和 pnpm 10。

```bash
cd frontend
pnpm install
pnpm dev
```

打开 <http://localhost:5173>。

### 默认账号

| 账号 | 密码 | 说明 |
| --- | --- | --- |
| `admin` | `123456` | 超级管理员，拥有全部权限 |
| `demo` | `123456` | 只读账号，用来看按钮级权限的效果 |

首次启动时会写入这两个账号。**上线前务必改掉密码**，同时更换 `admin-api.yaml` 里的 `Auth.AccessSecret`。

### 4. 冒烟测试

三个后端服务启动后：

```bash
bash scripts/smoke.sh
```

对着 admin-api 把健康检查、登录保护、权限、增删改查、个人中心、操作日志、字典、错误码、登出失效走一遍，共 169 项，全部通过说明后端是好的。除了 `admin`，还会用内置的演示账号 `demo` 检查访客能取字典数据、但看不到也管不了操作日志和字典管理。可以用 `BASE`、`ADMIN_USER`、`ADMIN_PASS` 覆盖默认值。

### 5. 健康检查

两个探针不需要登录，也不带 `/api/v1` 前缀，可以直接配给容器编排或负载均衡：

| 路径 | 含义 | 什么时候不是 200 |
| --- | --- | --- |
| `GET /healthz` | 存活探针：进程还在，能处理请求 | 基本不会 |
| `GET /readyz` | 就绪探针：Redis 能连上，到所有 RPC 服务的连接都已就绪 | 依赖没准备好时返回 503，恢复后自动变回 200 |

存活探针故意不检查依赖：依赖出问题时进程本身是健康的，重启解决不了。拿它当存活探针的话，依赖一抖动实例就会被反复重启。

### 6. 运行测试

```bash
cd backend
go build ./... && go vet ./... && go test ./...
```

单元测试不需要任何外部服务。数据层的测试（种子数据、超级管理员保护、状态字段、统计与个人资料、操作日志、字典）需要真实的 MySQL，默认跳过。要跑的话把 `GOMS_TEST_DSN` 指向一个可以随便写的库：库名必须以 `goms_test_` 开头（测试会清空里面的表），库不存在会自动创建。

```bash
GOMS_TEST_DSN='root:pass@tcp(127.0.0.1:3306)/goms_test_system'  go test ./rpc/system/internal/model/...
GOMS_TEST_DSN='root:pass@tcp(127.0.0.1:3306)/goms_test_example' go test ./rpc/example/internal/model/...
```

提交之前想按 CI 的口径先查一遍的话，在 `go build` 之前再跑两条：`gofmt -l .` 没有任何输出、`go mod tidy -diff` 没有差异才算通过。

推送到 GitHub 之后，Actions 会带着一个临时的 MySQL 把 gofmt、`go mod tidy`、上面这些检查和前端的 lint、构建再跑一遍，见[版本与发布](#版本与发布)。

## 权限模型

```
用户 ──< user_roles >── 角色 ──< role_menus >── 菜单（目录 / 菜单 / 按钮）
```

- 菜单有三种类型：**目录**、**菜单**（一个页面）、**按钮**（页面上的一个操作）。
- **权限码挂在菜单上**，形如 `system:user:create`。目录通常没有权限码，菜单可以有一个"查看"权限码，按钮必须有自己的权限码。
- 按钮被**禁用**后，它代表的权限码不再授予任何人；目录和菜单的"隐藏"只影响侧边栏显示。
- 角色绑定一组菜单；用户拥有若干角色，权限取并集。
- 编码为 `admin` 的角色是内置的超级管理员，不受权限码限制，也不能删除。超级管理员的侧边栏能看到所有没被隐藏的页面，不需要给它分配菜单；别的角色要看到哪个页面，仍然要把菜单分配给它。
- **超级管理员这条线只有超级管理员自己能碰**：分配超级管理员角色、修改超级管理员的资料和密码、启停或删除超级管理员，都要求操作者本身就是超级管理员。所以只有"用户管理"权限的人没法把自己提成超级管理员。系统也始终会保留至少一个启用的超级管理员。

后端每个接口在 logic 里声明自己需要的权限码：

```go
if err := l.svcCtx.Checker.Assert(l.ctx, perm.UserCreate); err != nil {
    return nil, err
}
```

前端用同一套权限码控制按钮显示，没有权限的元素不会被渲染：

```vue
<el-button v-perm="PERM.user.create" @click="openCreate">新增用户</el-button>
```

前端的隐藏只是为了体验，**真正的校验在后端**。

新增一个受权限控制的接口时，有四处要一起改：

1. `backend/api/admin/internal/perm/perm.go` 里加权限码常量；
2. 数据库里加一个"按钮"类型的菜单（在菜单管理页面操作，或写进 `rpc/system/internal/model/seed.go`），再分配给需要的角色；
3. `frontend/src/constants/perm.ts` 里加上同一个权限码；
4. `backend/common/oplog/routes.go` 里写上它的中文名称。不写也会记进操作日志，只是名称显示成"方法 + 路径"。

种子数据只在菜单表为空时写入，所以模板后来新增的菜单不会自动出现在已有的库里，要到菜单管理里手动加一次。

权限数据在 Redis 里缓存 10 分钟。用户的角色变化时清掉这个用户的缓存；角色或菜单变化时让全部缓存失效，都是立即生效。

## 登录保护

同一个用户名 **15 分钟内密码错了 5 次**就会被锁到这 15 分钟结束，期间密码正确也拒绝登录（业务码 `42900`）。目的是拖慢暴力猜密码，规则在 `backend/common/auth/login_throttle.go` 里：

- 从第一次失败开始计时，锁定之后不再累加。别人盯着一个账号刷，真正的使用者等窗口过去总能登进来。
- 不存在的用户名同样计数，否则从"有没有被锁定"就能看出哪些用户名是存在的。
- 用户名不区分大小写，换个写法不能绕过。
- 登录成功后清零。

要立即解锁，删掉 Redis 里的 `goms:auth:loginfail:<用户名>`（小写）。

## 操作日志

每一个会改动数据的请求（`POST` / `PUT` / `DELETE` / `PATCH`）都会被记一条：谁、什么时候、做了什么、结果如何。登录成功和登录失败也会记。在"系统管理 → 操作日志"里可以按用户、模块、结果、时间筛选，展开一行能看到请求参数、失败原因和浏览器标识，还能清理多少天之前的日志。

几个设计上的取舍，改动之前先了解一下：

- **异步写入，不拖慢请求**。admin-api 用一个全局中间件收集（`common/oplog`），在内存里攒成一批，交给 system.rpc 落库。队列满了或者落库失败只丢弃并打错误日志，不会重试，也不会影响业务请求。所以日志最多晚一两秒才出现。
- **密码不会进日志**。请求参数里名字带 `password`、`secret`、`token` 等字样的字段一律换成 `***`；超过 64KB 的请求体不记参数，记下来的参数最多保留 4000 字节，超出的部分截断。
- **有几种请求故意不记**：查询（`GET`）；没通过登录校验的请求；连用户名都没带的登录请求；账号锁定之后的尝试（登录接口返回 429）。后面三种谁都能不登录就发出来，记下来等于开了一个不登录也能往日志表里写数据的口子。并发写撞上锁返回的 429 不在此列：那是已登录用户的一次操作没有做成，照常记下来。
- **日志表需要清理**。`system.yaml` 里的 `OperationLogRetentionDays` 是保留天数（模板里是 90），启动后清理一次、之后每天清理一次，分批删除不锁表。不写或写 `0` 表示不自动清理，只能手动在页面上清。
- **"清理日志"这个操作本身也会被记下来**，而且是在清理之后才写入的，所以查得到是谁在什么时候清过日志。这个操作需要 `system:log:clear` 权限。
- **新加的页面超级管理员直接能看到**，别的角色要在角色管理里分配之后才看得到。操作日志默认只给超级管理员：种子数据不会把它分给"访客"角色。

## 字典管理

状态、类型这类枚举的显示名称和样式集中放在字典里维护，各个页面按**字典编码**取用，改一处全站生效。在"系统管理 → 字典管理"里，左边是字典类型，右边是选中类型的字典项：

- **字典类型**：一组取值的集合，例如 `sys_user_status`（用户状态）。编码创建后不能改，页面靠它取数据；下面还有字典项时不能删除。
- **字典项**：一个取值，包括显示名称（如"启用"）、键值（如 `1`，数据里实际存的值）、显示样式（`el-tag` 的类型，也可以是普通文字）、排序、状态。同一个字典里键值不能重复。

内置了 5 个字典，分别用在对应的页面上：

| 编码 | 名称 | 字典项 | 用在哪里 |
| --- | --- | --- | --- |
| `sys_normal_disable` | 通用启停 | 启用、禁用 | 各个管理页的状态标签 |
| `sys_user_status` | 用户状态 | 启用、禁用 | 用户管理的状态筛选 |
| `sys_menu_type` | 菜单类型 | 目录、菜单、按钮 | 菜单管理的"类型"列 |
| `sys_operation_result` | 操作结果 | 成功、失败 | 操作日志的结果列和筛选 |
| `sys_article_status` | 文章状态 | 已发布、草稿 | 文章管理的状态标签 |

在页面里用字典：

```vue
<script setup lang="ts">
import { useDict, useDictOptions } from '@/composables/useDict'
import { DICT_CODE, STATUS } from '@/types'

// 这个字典的全部字典项，取过一次之后走缓存
const statusItems = useDict(DICT_CODE.userStatus)
// 下拉框的选项（键值转成数字）；第二个参数是字典里没有时用的文案
const statusOptions = useDictOptions(DICT_CODE.userStatus, [
  { label: '启用', value: STATUS.enabled },
  { label: '禁用', value: STATUS.disabled },
])

// 按键值找一项：找不到说明字典里没有这个值
const statusLabel = (status: number) => statusItems.value.find((item) => item.value === String(status))?.label
</script>

<template>
  <!-- fallback 是字典里没有时用的文案 -->
  <DictTag
    :code="DICT_CODE.userStatus"
    :value="row.status"
    :fallback="[{ label: '启用', value: '1', tagType: 'success' }]"
  />
  <el-select v-model="filters.status">
    <el-option v-for="item in statusOptions" :key="item.value" :label="item.label" :value="item.value" />
  </el-select>
</template>
```

几个约定：

- **取数据只要登录**。`GET /api/v1/dict/data?codes=a,b` 返回启用着的字典和字典项（一次最多 50 个编码），所有登录用户都能调，因为任何页面渲染时都要用。管理类的接口需要 `system:dict:list / create / update / delete`，字典类型和字典项共用这四个权限码。
- **字典缺失时有兜底**。字典被停用、被删掉或者还没建时，`useDict` 得到空数组，页面用 `fallback` 里写死的文案（`StatusTag` 组件内置了"启用 / 禁用"）。所以删掉一个字典不会让页面空掉，只是不再跟着字典变。
- **前端有缓存**。字典取到之后整个登录期间放在内存里（`stores/dict.ts`），不再重复请求；在字典管理里改了会自动丢掉对应的缓存，别的页面下次进入时取到新的，已经打开的页面要刷新之后才会变。
- **已有部署升级**：内置字典在下次启动时自动写入（字典表是空的就写），"字典管理"菜单和三个按钮权限要在菜单管理里手动加，组件路径填 `system/dict/index`，权限码填 `system:dict:list`。

## 个人中心与首页

右上角的用户菜单里有"个人中心"，所有登录用户都能进，不需要任何权限码：

- **修改自己的资料**：昵称、邮箱、手机、头像（`PUT /api/v1/auth/profile`）。用户名、角色、状态只能由管理员在用户管理里改。
- **修改自己的密码**（`PUT /api/v1/auth/password`）：需要提供旧密码。改完之后这个用户的全部登录都会作废，包括当前这一个，所以要重新登录。

首页的四个数字（用户、角色、文章、在线用户）来自 `GET /api/v1/dashboard/summary`：admin-api 并行向 system.rpc、example.rpc 和 Redis 取数后汇总。"在线用户"指会话还没过期的用户，没点退出就关掉页面的人，要等到 token 过期后才不再计入。

## 接口一览

业务接口都带 `/api/v1` 前缀，统一返回 `{ code, msg, data }`，定义在 `backend/api/admin/admin.api`。"权限码"一栏是调用它需要的权限码，超级管理员不受限制；写"登录即可"的接口所有登录用户都能调。

| 模块 | 接口 | 说明 | 权限码 |
| --- | --- | --- | --- |
| 认证 | `POST /auth/login` | 登录，返回 `token` 和有效期 `expiresIn`（秒） | 不需要登录 |
| | `POST /auth/logout` | 登出，当前 token 立即失效 | 登录即可 |
| | `GET /auth/profile` | 当前用户信息：资料、可见的菜单树、权限码 | 登录即可 |
| | `PUT /auth/profile` | 修改自己的资料 | 登录即可 |
| | `PUT /auth/password` | 修改自己的密码，要带旧密码 | 登录即可 |
| 首页 | `GET /dashboard/summary` | 首页的四个统计数字 | 登录即可 |
| 用户 | `GET /users` | 用户列表，可按 `keyword`、`status` 筛选 | `system:user:list` |
| | `GET /users/:id` | 用户详情 | `system:user:list` |
| | `POST /users` | 新增用户 | `system:user:create` |
| | `PUT /users/:id` | 修改资料和角色；用户名、密码、状态不在这里改 | `system:user:update` |
| | `DELETE /users/:id` | 删除用户 | `system:user:delete` |
| | `PUT /users/:id/status` | 启用 / 禁用 | `system:user:status` |
| | `PUT /users/:id/password` | 重置密码 | `system:user:password` |
| 角色 | `GET /roles` | 角色列表，可按 `keyword` 筛选 | `system:role:list`（或者 `system:user:create`、`system:user:update`） |
| | `GET /roles/:id` | 角色详情，带上它绑定的菜单 ID | `system:role:list` |
| | `POST /roles` | 新增角色，可以同时指定菜单 | `system:role:create` |
| | `PUT /roles/:id` | 修改角色 | `system:role:update` |
| | `DELETE /roles/:id` | 删除角色 | `system:role:delete` |
| | `PUT /roles/:id/menus` | 给角色分配菜单 | `system:role:update` |
| 菜单 | `GET /menus` | 菜单树（管理用，包含全部菜单） | `system:menu:list`（或者 `system:role:create`、`system:role:update`） |
| | `POST /menus` | 新增菜单 | `system:menu:create` |
| | `PUT /menus/:id` | 修改菜单 | `system:menu:update` |
| | `DELETE /menus/:id` | 删除菜单 | `system:menu:delete` |
| 操作日志 | `GET /logs` | 日志列表，可按 `keyword`、`module`、`result`、`startTime`、`endTime` 筛选 | `system:log:list` |
| | `DELETE /logs` | 清理 `before` 这个时间之前的日志 | `system:log:clear` |
| 字典 | `GET /dict/data` | 按编码取字典数据，`codes` 逗号分隔，一次最多 50 个；只返回启用着的 | 登录即可 |
| | `GET /dict/types` | 字典类型列表，可按 `keyword`、`status` 筛选 | `system:dict:list` |
| | `POST /dict/types` | 新增字典类型 | `system:dict:create` |
| | `PUT /dict/types/:id` | 修改字典类型，编码不能改 | `system:dict:update` |
| | `DELETE /dict/types/:id` | 删除字典类型，下面还有字典项时不能删 | `system:dict:delete` |
| | `GET /dict/items` | 某个字典下的全部字典项，按排序值升序；要带 `typeCode` | `system:dict:list` |
| | `POST /dict/items` | 新增字典项 | `system:dict:create` |
| | `PUT /dict/items/:id` | 修改字典项 | `system:dict:update` |
| | `DELETE /dict/items/:id` | 删除字典项 | `system:dict:delete` |
| 文章（示例） | `GET /articles` | 文章列表，可按 `keyword` 筛选 | `example:article:list` |
| | `GET /articles/:id` | 文章详情 | `example:article:list` |
| | `POST /articles` | 新增文章 | `example:article:create` |
| | `PUT /articles/:id` | 修改文章 | `example:article:update` |
| | `DELETE /articles/:id` | 删除文章 | `example:article:delete` |

- **两个列表接口对"能新增、修改"的人也放开**：新增、修改用户的表单里有角色下拉，所以角色列表还接受 `system:user:create` 或 `system:user:update`；给角色分配权限时要选菜单，所以菜单树还接受 `system:role:create` 或 `system:role:update`。有其中任意一个权限码就能调。
- **分页参数**：`page` 从 1 开始，`pageSize` 默认 10、最大 100。字典项列表不分页。
- 健康检查 `GET /healthz`、`GET /readyz` 不带 `/api/v1` 前缀，也不需要登录，见[健康检查](#5-健康检查)。

## 新增一个微服务

以一个订单服务为例。

1. **写 proto 并生成代码**。在 `backend/rpc/` 下新建 `order/order.proto`，然后：

   ```bash
   cd backend/rpc/order
   goctl rpc protoc order.proto --go_out=. --go-grpc_out=. --zrpc_out=. --style go_zero -m
   ```

2. **接入公共能力**。照着 `rpc/example` 抄四样东西：`internal/config/config.go` 里加 `database.DatabaseConf` 和 `Nacos registry.NacosConf`；`internal/svc/service_context.go` 里连数据库、执行迁移；`order.go` 里加上：

   ```go
   s.AddUnaryInterceptors(interceptor.UnaryServer()) // 还原调用者身份，把业务错误编码进 gRPC status
   logmask.Install()                                 // 日志脱敏，要放在 MustNewServer 之后
   c.Nacos.MustRegister(c.Name, c.ListenOn)          // 注册到 Nacos
   ```

3. **写业务逻辑**，都在 `internal/logic/order/` 里。返回错误时用 `errorx.New(错误码, "提示")`，API 层能原样拿到业务码。

4. **让 admin-api 能调用它**：在 `api/admin/internal/config/config.go` 里加 `OrderRpc zrpc.RpcClientConf`，yaml 里加上超时配置；在 `internal/svc/service_context.go` 里照着 `system.rpc` 的写法创建客户端（`c.Nacos.Target("order.rpc")`、`interceptor.UnaryClient()`），把连接加进 `conns`、服务名加进 `rpcNames`，启动时的等待和 `/readyz` 就绪检查都会用到。

5. **在 `admin.api` 里加接口**，然后重新生成：

   ```bash
   cd backend/api/admin
   goctl api go --api admin.api --dir . --style go_zero --home ../../.goctl
   ```

   goctl 不会覆盖已有的文件，只生成新接口的 handler、logic 和 `types.go`。它还会顺手生成一个空的 `internal/middleware/auth_middleware.go`，项目用的是 `common/middleware` 里的实现，把它删掉即可。logic 里记得调用 `Checker.Assert`。

6. **在菜单管理里加一个菜单**，"组件路径"填 `src/views` 下对应的文件（例如 `order/list/index`），前端会按菜单自动注册路由；再给它分配"查看"按钮和权限码。超级管理员不用分配就能看到，其它角色要分配之后才能看到。

   要进容器部署的话还有三处：`deploy/Dockerfile` 里多编一个二进制，`deploy/config/` 下多一份它的配置，`deploy/docker-compose.yml` 里照着 `example-rpc` 加一个服务。

## 部署

一台装了 Docker（带 compose 插件）的服务器就能跑。后端三个服务和前端各打成镜像，和 MySQL、Redis、Nacos 放在同一个 compose 项目里；前端由 Nginx 托管，`/api` 在容器网络里直接转给 admin-api，浏览器只和 80 端口打交道。

```mermaid
flowchart LR
    B[浏览器] -->|:80| W[web<br/>Nginx：静态文件，/api 转发]
    W -->|/api| A[admin-api]
    A --> S[system-rpc] & E[example-rpc]
    A -.-> R[(Redis)]
    S -.-> R
    S & E -.-> M[(MySQL)]
    A & S & E -.-> N[(Nacos)]
```

- **只有前端对外**：web 容器占用 `WEB_PORT`（默认 80）。admin-api 的 8888 只绑在服务器的 `127.0.0.1` 上，留给排障和 `scripts/smoke.sh`；两个 RPC 服务完全不映射端口，它们不做登录校验，只有同一个 compose 网络里的 admin-api 能连。
- **应用服务挂在 `app` 这个 profile 下**：`docker compose up -d` 照旧只起 MySQL、Redis、Nacos（本地开发用），`docker compose --profile app up -d --build` 才连应用一起。

### 第一次部署

1. 把仓库放到服务器上（`git clone` 或直接上传），进到 `deploy/` 目录：

   ```bash
   cp .env.example .env
   ```

   按里面的注释填：三个基础服务的密码，以及"应用"那一段的 `NACOS_ADMIN_PASSWORD` 和 `ADMIN_JWT_SECRET`。后者是签发登录 token 的密钥，至少 32 个字符：

   ```bash
   openssl rand -hex 32
   ```

   `.env` 不会被提交。

2. 起配套服务，并初始化 Nacos 的管理员密码（和[快速开始](#1-启动配套服务)里是同一个操作）：

   ```bash
   docker compose up -d mysql redis nacos
   docker compose ps                   # 三个都 healthy 之后
   curl -X POST 'http://127.0.0.1:8080/v3/auth/user/admin' -d 'password=你的密码'
   ```

   这个密码要和 `.env` 里的 `NACOS_ADMIN_PASSWORD` 一致，后端靠它连接 Nacos。

3. 回到仓库根目录，一条命令部署：

   ```bash
   bash scripts/deploy.sh
   ```

   它会检查 `.env` 里必填的项、拉配套服务的镜像、构建后端和前端镜像、启动，等 admin-api 就绪，最后跑一遍 `scripts/smoke.sh`。管理员的密码不是默认值的话，冒烟测试要用你的账号登录：

   ```bash
   ADMIN_PASS='你的密码' bash scripts/deploy.sh
   ```

   国内网络构建慢的话，把 `.env` 里 `GOPROXY`、`NPM_REGISTRY` 换成注释里给的镜像站。

### 日常更新

```bash
git pull
bash scripts/deploy.sh               # 全部更新
bash scripts/deploy.sh web           # 只改了前端
bash scripts/deploy.sh admin-api     # 只动了 admin-api
```

库里的数据不会被动：表结构由服务启动时增量迁移，种子数据只在表为空时写入。模板后来新增的页面（比如字典管理）不会自动出现在已有的库里，要到菜单管理里加一次。

常用的排查命令，在 `deploy/` 下执行：

```bash
docker compose --profile app ps                                  # 谁在跑、健康不健康
docker compose --profile app logs -f --tail=100 admin-api
curl -s http://127.0.0.1:8888/readyz                             # Redis 和两个 RPC 是不是都通了
```

回到上一个版本：`git checkout <上一个版本的标签>` 之后重新跑 `bash scripts/deploy.sh`。表结构的迁移只加不减，旧版本多半还能用；跨了大版本的话先备份数据库。

### 部署用的配置

应用在容器里加载的不是 `backend/**/etc/*.yaml`，而是 `deploy/config/` 下的同名文件，里面的值全部写成占位符，从环境变量读：

```yaml
DataSource: root:${MYSQL_ROOT_PASSWORD}@tcp(mysql:3306)/admin_system
```

这些变量由 compose 从 `.env` 带进容器（见 `docker-compose.yml` 里应用服务的 `environment`）。几个约定：

- **占位符是拿 `os.ExpandEnv` 对整个文件展开的**：没设的环境变量会变成空串，也不支持默认值语法；文件里不能出现别的美元符号，注释里也不行，会被当成变量吃掉。
- **没填 `ADMIN_JWT_SECRET` 时 admin-api 起不来**：密钥是空的服务拒绝启动，容器会一直重启，原因在日志里。
- **新增配置项时两边一起改**：`etc/*.yaml` 和 `deploy/config/*.yaml` 各有一份。每个服务的 `internal/config` 包里有一个测试会把部署模板真的加载一遍，模板漏了必填字段会直接失败。
- **MySQL 的密码里如果有 `@`、`:`、`/` 这类字符**，拼进 DSN 会被当成分隔符。换成只含字母数字的密码，或者按 MySQL 的规则做百分号转义之后再填。
- **时区**：应用容器和 MySQL 容器用的是同一个 `TZ`（默认 `Asia/Shanghai`）。库里的时间是不带时区的本地时间，两边要一致。

## 配置说明

| 服务 | 端口 | 配置文件 |
| --- | --- | --- |
| admin-api | 8888 | `backend/api/admin/etc/admin-api.yaml` |
| system.rpc | 9101 | `backend/rpc/system/etc/system.yaml` |
| example.rpc | 9102 | `backend/rpc/example/etc/example.yaml` |
| 前端开发服务器 | 5173 | `frontend/vite.config.ts`（`/api` 代理到 admin-api） |
| MySQL | 3306 | `deploy/.env` |
| Redis | 6379 | `deploy/.env` |
| Nacos | 8848（服务）、9848（gRPC）、8080（控制台） | `deploy/.env` |

几个常用的配置项：

- **`Auth.AccessSecret` / `Auth.AccessExpire`**：JWT 的签名密钥和有效期（秒），默认 24 小时。
- **`OperationLogRetentionDays`**（`system.yaml`）：操作日志保留多少天，不写或写 `0` 表示不自动清理。
- **数据库连接池和慢 SQL**（`system.yaml`、`example.yaml` 顶层的 `MaxOpenConns`、`MaxIdleConns`、`ConnMaxLifetime`、`SlowThreshold`）：都有默认值（`100`、`10`、`1h`、`1s`），不写就用默认值；`SlowThreshold` 写 `0` 表示不记录慢 SQL。
- **新增配置项要标成可选**：go-zero 要求配置文件里出现每一个字段，不加 `json:",optional"`（或 `json:",default=..."`）的话，已有的部署用原来的配置文件就启动不了。
- **`Nacos.Enabled`**：设为 `false` 时 RPC 服务不注册，admin-api 只能用 yaml 里的 `Endpoints` 直连，适合没有 Nacos 的环境。
- **`Nacos.Ip`**：注册到 Nacos 的 IP。机器上有多个网卡（VPN、虚拟网卡）时自动取到的可能不对，这时显式写上局域网 IP。
- **`Nacos` 的账号密码不会出现在日志里**：连接目标只有服务名，账号密码留在进程内存里，见 `common/registry`。

## 常见问题

**本机开着代理（Clash 等），服务注册后过几分钟就掉线，或者接口一直超时。**
Go 的 gRPC 和 HTTP 客户端会读取 `HTTPS_PROXY` / `HTTP_PROXY` 环境变量，只放行 `NO_PROXY` 里的地址。内网的 Nacos、RPC 地址走了代理，连接会被代理回收。把内网地址加进 `NO_PROXY` 再启动服务，例如：

```bash
NO_PROXY=localhost,127.0.0.1,192.168.0.0/16 go run ./api/admin -f api/admin/etc/admin-api.local.yaml
```

检测到这种情况时，服务启动日志里会有一条提醒。

**刚启动的几秒内接口返回 503 / 504。**
admin-api 启动时会先等 RPC 连接就绪（最多 10 秒）再开始对外服务。某个 RPC 服务没有启动时，调用它的接口会返回"依赖的服务暂不可用"，服务起来之后自动恢复。

**RPC 服务一直在运行，接口却总是返回"依赖的服务暂不可用"。**
多半是注册到 Nacos 的地址连不上。最常见的是换了网络（比如带着电脑换了 Wi-Fi），配置里的 `Nacos.Ip` 还是原来的 IP：服务照常注册成功，admin-api 却连不上那个地址。看 RPC 服务的启动日志，`registered system.rpc at x.x.x.x:9101` 里的地址就是它对外注册的地址，应该是这台机器当前的 IP。把 `Nacos.Ip` 改过来，或者删掉这一项让它自动获取。[容器部署](#部署)时它是 compose 网络内的地址，自动取到的就是对的，不用配 `Nacos.Ip`。

**数据库和应用不在同一个网络（比如隔着 VPN）时，接口偶尔返回"依赖的服务响应超时"。**
这时一条 SQL 就是一次网络往返，网络稍有抖动就容易超过默认的超时。超时一共有三处，单位都是毫秒，可以一起调大：`admin-api.yaml` 顶层的 `Timeout`（默认 3000）和 `SystemRpc.Timeout`、`ExampleRpc.Timeout`（默认 2000），以及 `system.yaml`、`example.yaml` 顶层的 `Timeout`（默认 2000）。

**登录时提示"登录失败次数过多，请 15 分钟后再试"。**
这个用户名在 15 分钟内密码错了 5 次，被暂时锁定了。等窗口过去会自动解锁，急着用的话见上面[登录保护](#登录保护)里的办法。

**刷新页面后被送回登录页。**
token 已经失效，或者登录已过期。如果页面提示"获取用户信息失败"，是后端依赖暂时不可用，稍后重新登录即可。

**端口被占用。**
配套服务的端口在 `deploy/.env` 里改；后端三个服务的端口在各自的 yaml 里改，前端代理地址在 `frontend/vite.config.ts` 里改。Nacos 有个例外：客户端固定用"服务端口 + 1000"和 Nacos 通信，改了 `NACOS_PORT` 就要把 `NACOS_GRPC_PORT` 一起改成 `NACOS_PORT + 1000`，否则服务注册不上。

**RPC 端口（9101、9102）能从别的机器访问到。**
RPC 服务之间靠内网互信，本身不做登录校验，调用者的身份是 admin-api 放在请求头里带过去的。能连上这两个端口就等于能直接读写数据，所以部署时**只让 admin-api 所在的内网能访问它们**，不要把端口映射到公网，也不要在云主机的安全组里放开通行。

## 约定

- **统一响应**：所有接口都返回 `{ code, msg, data }`，`code` 为 0 表示成功。
- **错误码是 5 位数字**：前 3 位是 HTTP 状态码，后 2 位是序号。例如 `40001`（用户名或密码错误）、`40300`（没有操作权限）、`50400`（依赖的服务响应超时）。全部错误码定义在 `backend/common/errorx/errorx.go`，接口出错时 HTTP 状态码和它对得上：

  | 错误码 | 含义 |
  | --- | --- |
  | `40000` | 参数校验失败 |
  | `40001` | 用户名或密码错误 |
  | `40002` | 账号已被禁用 |
  | `40003` | 记录已存在：用户名、角色编码、字典编码、同一字典下的键值、路由地址、权限码都不能重复 |
  | `40004` | 存在关联数据，不允许操作：菜单下还有子菜单、角色还有用户在用、字典下还有字典项；系统要保留至少一个启用的超级管理员，也是它 |
  | `42900` | 请求过于频繁：登录失败次数过多被锁定，或者并发的写操作撞上了锁，重试一般就能成功 |
  | `40100` | 未登录或登录已失效 |
  | `40300` | 没有操作权限 |
  | `40400` | 记录不存在 |
  | `49900` | 请求在完成前被调用方取消（浏览器关闭、刷新页面） |
  | `50000` | 服务器内部错误 |
  | `50300` | 依赖的服务不可用：Redis 没连上，或者 RPC 服务没有可用实例 |
  | `50400` | 依赖的服务响应超时 |
- **日志里不出现敏感信息**：密码、token、`Authorization` 头、带账号密码的地址在写日志前都会被替换成 `***`。

## 版本与发布

版本号遵循[语义化版本](https://semver.org/lang/zh-CN/)，每个版本改了什么记在 [CHANGELOG.md](CHANGELOG.md) 里。

发一个新版本：

1. 把这次的变化写到 `CHANGELOG.md` 里：在「未发布」下面写好改动，发版时把这一段的标题改成 `## [vX.Y.Z] - 日期`，上面再留一个新的空「未发布」，文件末尾补上这个版本的对比链接。
2. 打标签并推送：

   ```bash
   git tag -a vX.Y.Z -m "vX.Y.Z"
   git push origin vX.Y.Z
   ```

3. 剩下的交给 [Actions](https://github.com/hequan2017/go-micro-services-admin/actions)：先跑一遍后端检查（gofmt、`go mod tidy`、build、vet、全部测试，数据层的测试连一个临时的 MySQL）和前端的 lint、构建，全部通过后自动创建 [Release](https://github.com/hequan2017/go-micro-services-admin/releases)，发布说明就是 `CHANGELOG.md` 里对应版本的那一段。

每次推送到 `main` 也会跑同一套检查。测试没通过就不会发 Release：先在 `main` 上修好，再删掉这个还没发布的标签，在修好的提交上重新打。已经发出去的版本不要删标签重打，版本号写错了就再发一个更高的。

## License

待定。
