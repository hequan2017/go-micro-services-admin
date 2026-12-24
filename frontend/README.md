# frontend

后台管理的前端：Vue 3 + Element Plus + Vite + TypeScript。只和后端的 admin-api 通信，不直接访问 RPC 服务。

## 开发

需要 Node.js `^22.18.0 || >=24.12.0` 和 pnpm 10。

```sh
pnpm install
pnpm dev
```

打开 <http://localhost:5173>。开发服务器把 `/api` 代理到 `http://127.0.0.1:8888`（见 `vite.config.ts` 的 `server.proxy`），所以要先启动后端。

## 其它命令

| 命令 | 作用 |
| --- | --- |
| `pnpm build` | 类型检查并打包到 `dist/` |
| `pnpm type-check` | 只做类型检查（vue-tsc） |
| `pnpm lint` | oxlint + ESLint，会自动修复 |
| `pnpm format` | 用 Prettier 格式化 `src/` |
| `pnpm preview` | 本地预览打包结果 |

## 配置

- `.env`：`VITE_APP_TITLE`，显示在登录页和浏览器标签上。
- `.env.development` / `.env.production`：`VITE_API_BASE_URL`，接口前缀，默认都是 `/api/v1`。
  开发时由 Vite 代理到 admin-api。部署时在 Nginx 等网关里把 `/api` 转发到 admin-api；
  前后端域名不同的话，直接把它改成后端的完整地址，admin-api 已经允许跨域。

## 目录

```
src/
├── api/          # 接口封装和 axios 实例：统一错误提示，401 自动回登录页
├── components/   # 通用组件：AppIcon、AppPagination、StatusTag
├── composables/  # useList：列表页的查询、分页、加载状态
├── constants/    # perm.ts 权限码，和后端的 perm 包一一对应
├── directives/   # v-perm：没有权限码时把元素移除
├── layouts/      # 后台布局：侧边栏、顶栏、面包屑
├── router/       # 静态路由、按菜单动态注册的路由、登录守卫
├── stores/       # Pinia：用户信息与权限码（user）、侧边栏与暗色模式（app）
├── styles/       # 全局样式
├── types/        # 接口的类型定义
├── utils/        # token 存取、格式化、确认框、菜单树、路径等工具
└── views/        # 页面
```

## 新增一个页面

1. 在 `src/views/` 下建好页面，例如 `src/views/order/list/index.vue`。
2. 在"菜单管理"里加一个菜单，组件路径填 `order/list/index`。前端按这个路径自动注册路由，不用改 `router/`。
3. 页面上需要权限控制的按钮写成 `<el-button v-perm="PERM.order.create">`。权限码要在两处各加一份：
   `constants/perm.ts` 和后端的 `api/admin/internal/perm/perm.go`，再在"菜单管理"里加一个对应的"按钮"并分配给角色。

## 约定

- **Element Plus 按需引入**：模板里直接写 `<el-button>`，代码里直接用 `ElMessage`，不用 import。图标仍要从 `@element-plus/icons-vue` 引入。
- **`src/auto-imports.d.ts` 和 `src/components.d.ts`** 由 unplugin 自动生成，已经入库，不要手改。
- **前端的权限控制只是体验**：`v-perm` 隐藏了按钮，不代表安全，真正的校验在后端。
