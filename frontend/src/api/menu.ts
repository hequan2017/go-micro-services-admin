import { http } from './request'
import type { Menu, MenuCreateReq, MenuUpdateReq } from '@/types'

/** 完整的菜单树，包含按钮 */
export function getMenuTree() {
  return http.get<{ list: Menu[] }>('/menus')
}

export function createMenu(data: MenuCreateReq) {
  return http.post<{ id: number }>('/menus', data)
}

export function updateMenu({ id, ...data }: MenuUpdateReq) {
  return http.put<void>(`/menus/${id}`, data)
}

export function deleteMenu(id: number) {
  return http.delete<void>(`/menus/${id}`)
}
