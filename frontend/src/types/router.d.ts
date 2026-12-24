import 'vue-router'

// 给路由的 meta 补充类型定义
declare module 'vue-router' {
  interface RouteMeta {
    /** 页面标题，显示在浏览器标签和面包屑里 */
    title?: string
    /** 菜单图标名 */
    icon?: string
    /** 不需要登录就能访问 */
    public?: boolean
  }
}

export {}
