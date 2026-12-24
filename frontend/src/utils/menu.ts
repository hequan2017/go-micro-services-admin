import type { Menu } from '@/types'

/** 后端返回的叶子节点 children 是 null，el-tree、el-table、el-tree-select 都要求是数组 */
export function normalizeMenuTree(menus: Menu[]): Menu[] {
  return menus.map((menu) => ({
    ...menu,
    children: menu.children?.length ? normalizeMenuTree(menu.children) : [],
  }))
}

/** 收集一棵菜单树里所有节点的 ID */
export function collectMenuIds(menus: Menu[]): number[] {
  return menus.flatMap((menu) => [menu.id, ...collectMenuIds(menu.children ?? [])])
}

/** 从菜单树里去掉某个节点和它的整个子树。给"上级菜单"挑选项时用，避免把自己挂到自己下面 */
export function excludeMenuSubtree(menus: Menu[], excludedId: number): Menu[] {
  return menus
    .filter((menu) => menu.id !== excludedId)
    .map((menu) => ({
      ...menu,
      children: excludeMenuSubtree(menu.children ?? [], excludedId),
    }))
}
