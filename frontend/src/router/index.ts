import { ref } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

import { ApiError, CODE_UNAUTHORIZED } from '@/api/error'
import { useUserStore } from '@/stores/user'
import type { Menu } from '@/types'
import { firstLeafPath, joinPath } from '@/utils/path'

/** 布局路由的名字，登录后动态添加的页面都挂在它下面 */
export const LAYOUT_ROUTE_NAME = 'layout'

// 菜单里的 component 字段对应 src/views 下的文件，例如 system/user/index
const viewModules = import.meta.glob('@/views/**/*.vue')

/** 登录后的首页：取菜单树里的第一个页面，拿到菜单前先指向 403 */
const homePath = ref('/403')

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', public: true },
  },
  {
    path: '/403',
    name: 'forbidden',
    component: () => import('@/views/error/403.vue'),
    meta: { title: '没有权限' },
  },
  {
    path: '/',
    name: LAYOUT_ROUTE_NAME,
    component: () => import('@/layouts/AdminLayout.vue'),
    // 子路由由后端返回的菜单树生成，见 addDynamicRoutes。
    // 这里不写 redirect：跳到哪个首页要等拿到菜单之后才知道，由下面的守卫处理
    children: [
      {
        // 个人中心不属于任何一个菜单，所有登录用户都能进
        path: 'profile',
        name: 'profile',
        component: () => import('@/views/profile/index.vue'),
        meta: { title: '个人中心' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/error/404.vue'),
    meta: { title: '页面不存在' },
  },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

// ---- 动态路由 ----

const addedRouteNames: string[] = []

/** 把菜单树转成路由并注册到布局下面。每次调用前会先清掉上一次注册的 */
export function addDynamicRoutes(menus: Menu[]) {
  resetDynamicRoutes()
  const dynamicRoutes = menus.map((menu) => toRoute(menu, ''))
  for (const route of dynamicRoutes) {
    addRoute(route)
  }
  const first = dynamicRoutes[0]
  // 一个菜单都没有时回到 403。不能留着上一次的首页：那是一个已经清掉的路由，跳过去只会到 404
  homePath.value = first ? firstLeafPath(first) : '/403'
}

export function resetDynamicRoutes() {
  for (const name of addedRouteNames) {
    router.removeRoute(name)
  }
  addedRouteNames.length = 0
}

function addRoute(route: RouteRecordRaw) {
  if (typeof route.name === 'string') addedRouteNames.push(route.name)
  router.addRoute(LAYOUT_ROUTE_NAME, route)
}

/** 目录生成带子路由的分组，菜单生成一个页面；子菜单的相对路径会拼成完整地址 */
function toRoute(menu: Menu, basePath: string): RouteRecordRaw {
  const path = joinPath(basePath, menu.path)
  const name = `menu-${menu.id}`
  const meta = { title: menu.name, icon: menu.icon }

  if (menu.children?.length) {
    const children = menu.children.map((child) => toRoute(child, path))
    return { path, name, meta, children, redirect: firstLeafPath({ path, children }) }
  }
  return { path, name, meta, component: resolveView(menu.component) }
}

/** 按菜单里配置的组件路径找到页面文件；找不到时显示 404，不影响其它菜单 */
function resolveView(component: string) {
  const loader = viewModules[`/src/views/${component}.vue`]
  return loader ?? (() => import('@/views/error/404.vue'))
}

// ---- 守卫 ----

router.beforeEach(async (to) => {
  const userStore = useUserStore()

  // 登录页不需要登录；已登录的用户再去登录页，直接送回首页
  if (to.meta.public) {
    return to.name === 'login' && userStore.token ? { path: '/' } : true
  }

  if (!userStore.token) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  // 登录后第一次进入页面：先取用户信息和菜单，注册动态路由
  if (!userStore.loaded) {
    try {
      await userStore.fetchProfile()
    } catch (error) {
      userStore.reset()
      // 取用户信息的请求设置了 silent。登录失效（401）已经由拦截器提示过；
      // 其它原因（依赖超时、服务不可用）不提示的话，用户只会看到莫名回到了登录页
      if (!(error instanceof ApiError && error.code === CODE_UNAUTHORIZED)) {
        ElMessage.error(
          `获取用户信息失败：${error instanceof Error ? error.message : '请稍后重试'}`,
        )
      }
      return { path: '/login', query: { redirect: to.fullPath } }
    }
    addDynamicRoutes(userStore.menus)
    // 路由是刚注册的，用同样的地址重新导航一次才会命中。查询参数和锚点要单独带上：
    // 只给 path 的话，地址里的 ? 和 # 后面的部分会被丢掉
    return { path: to.path, query: to.query, hash: to.hash, replace: true }
  }

  // 访问根地址：跳到菜单里的第一个页面；一个菜单都没有时是 403
  if (to.name === LAYOUT_ROUTE_NAME) {
    return { path: homePath.value, replace: true }
  }

  return true
})

// 导航确认之后才改页面标题。放在 beforeEach 里的话，中途被重定向的导航也会把标题改掉
router.afterEach((to) => {
  const appTitle = import.meta.env.VITE_APP_TITLE
  document.title = to.meta.title ? `${to.meta.title} · ${appTitle}` : appTitle
})

export default router
