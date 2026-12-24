/** 把菜单路径拼成完整的路由地址。子菜单的 path 是相对路径，需要接在上级路径后面 */
export function joinPath(parent: string, child: string): string {
  if (child.startsWith('/')) return child
  if (!parent) return `/${child}`
  return `${parent.replace(/\/$/, '')}/${child}`
}

/** 取出路由树里的第一个叶子节点的地址，用作这个路由的默认跳转目标 */
export function firstLeafPath(route: { path: string; children?: RouteLike[] }): string {
  const child = route.children?.[0]
  return child ? firstLeafPath(child) : route.path
}

interface RouteLike {
  path: string
  children?: RouteLike[]
}
