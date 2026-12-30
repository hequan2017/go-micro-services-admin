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

- `.env`：`VITE_APP_TITLE`，显示在登录页、侧边栏和浏览器标签上。
- `.env.development` / `.env.production`：`VITE_API_BASE_URL`，接口前缀，默认都是 `/api/v1`。
  开发时由 Vite 代理到 admin-api。部署时在 Nginx 等网关里把 `/api` 转发到 admin-api，仓库自带的写法在
  `deploy/nginx.conf`（见根目录 README 的[部署](../README.md#部署)）；前后端域名不同的话，直接把它改成后端的完整地址，admin-api 已经允许跨域。

## 目录

```
src/
├── api/          # 接口封装和 axios 实例：统一错误提示，401 自动回登录页
├── components/   # 通用组件：AppIcon、AppPagination、StatusTag、DictTag
├── composables/  # useList：列表页的查询、分页、加载状态；useDict：按编码取字典项
├── constants/    # perm.ts 权限码，和后端的 perm 包一一对应
├── directives/   # v-perm：没有权限码时把元素移除
├── layouts/      # 后台布局：侧边栏、顶栏、面包屑
├── router/       # 静态路由、按菜单动态注册的路由、登录守卫
├── stores/       # Pinia：用户信息与权限码（user）、侧边栏与暗色模式（app）、字典缓存（dict）
├── styles/       # 全局样式
├── types/        # 接口的类型定义，以及和后端对应的常量（STATUS、DICT_CODE 等）
├── utils/        # token 存取、格式化、确认框、菜单树、路径、校验规则等工具
└── views/        # 页面
```

## 页面

登录后前端按后端返回的菜单树注册路由：菜单里的"组件路径"就是 `src/views` 下的文件（不带后缀），例如 `system/user/index` 对应 `src/views/system/user/index.vue`。

| 页面 | 文件（`src/views/` 下） | 路由 | 列表接口的权限码 |
| --- | --- | --- | --- |
| 登录 | `login/index.vue` | 静态路由 `/login` | 不需要登录 |
| 403 / 404 | `error/403.vue`、`error/404.vue` | 静态路由 `/403` 和兜底的 `*` | 登录即可 |
| 首页 | `dashboard/index.vue` | 菜单"首页" | 登录即可 |
| 个人中心 | `profile/index.vue` | 静态路由 `/profile`，不属于任何菜单 | 登录即可 |
| 用户管理 | `system/user/index.vue` | 菜单 | `system:user:list` |
| 角色管理 | `system/role/index.vue` | 菜单 | `system:role:list` |
| 菜单管理 | `system/menu/index.vue` | 菜单 | `system:menu:list` |
| 字典管理 | `system/dict/index.vue` | 菜单 | `system:dict:list` |
| 操作日志 | `system/log/index.vue` | 菜单 | `system:log:list` |
| 文章管理（示例） | `example/article/index.vue` | 菜单 | `example:article:list` |

页面上新增、修改、删除这类按钮另外需要自己的权限码，和后端一致，见 `src/constants/perm.ts`。

## 新增一个页面

1. 在 `src/views/` 下建好页面，例如 `src/views/order/list/index.vue`。
2. 在"菜单管理"里加一个菜单，组件路径填 `order/list/index`。前端按这个路径自动注册路由，不用改 `router/`。
3. 页面上需要权限控制的按钮写成 `<el-button v-perm="PERM.order.create">`。权限码要在两处各加一份：
   `constants/perm.ts` 和后端的 `api/admin/internal/perm/perm.go`，再在"菜单管理"里加一个对应的"按钮"并分配给角色。
4. 页面上的状态、类型这类枚举用字典来显示名称和样式，见下面[字典](#字典)。

## 字典

状态、类型这类枚举的显示名称和样式放在后端的字典里（"系统管理 → 字典管理"），页面按**字典编码**取用，改一处全站生效：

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
const statusLabel = (status: number) =>
  statusItems.value.find((item) => item.value === String(status))?.label
</script>

<template>
  <!-- 按字典把值显示成标签，fallback 是字典里没有这一项时用的文案 -->
  <DictTag
    :code="DICT_CODE.menuType"
    :value="row.type"
    :fallback="[{ label: '目录', value: '1', tagType: 'primary' }]"
  />
  <!-- 启用 / 禁用标签，默认取通用启停字典 -->
  <StatusTag :status="row.status" />
  <!-- 含义不是普通启停的，传自己的字典 -->
  <StatusTag
    :status="row.status"
    enabled-text="已发布"
    disabled-text="草稿"
    :dict-code="DICT_CODE.articleStatus"
  />
  <el-select v-model="filters.status">
    <el-option v-for="item in statusOptions" :key="item.value" :label="item.label" :value="item.value" />
  </el-select>
</template>
```

- **`useDict`** 传一个编码得到它的字典项（`DictItem[]`），传多个编码得到以编码为键的对象。字典不存在或者已停用时是空数组，请求失败时不提示、下次用到再试。
- **取过一次就缓存**：字典放在内存里（`stores/dict.ts`），整个登录期间不再重复请求；在字典管理里改了会自动丢掉对应的缓存。
- **字典缺失时页面不能空掉**：`DictTag`、`StatusTag` 用 `fallback` 里写死的文案，下拉框用 `useDictOptions` 的第二个参数。所以新写一个用字典的地方时，兜底文案也要一起写。
- **编码写在 `types/index.ts` 的 `DICT_CODE` 里**，和后端的种子数据一一对应，编码定下之后不要改。

字典的概念、内置的字典和后端接口见根目录的 [README](../README.md#字典管理)。

## 约定

- **Element Plus 按需引入**：模板里直接写 `<el-button>`，代码里直接用 `ElMessage`，不用 import。图标仍要从 `@element-plus/icons-vue` 引入。
- **`src/auto-imports.d.ts` 和 `src/components.d.ts`** 由 unplugin 自动生成，已经入库，不要手改。
- **前端的权限控制只是体验**：`v-perm` 隐藏了按钮，不代表安全，真正的校验在后端。
