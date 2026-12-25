import { http } from './request'
import type {
  PageResp,
  Role,
  RoleCreateReq,
  RoleDetailResp,
  RoleListReq,
  RoleUpdateReq,
} from '@/types'

export function listRoles(params: RoleListReq) {
  return http.get<PageResp<Role>>('/roles', { params })
}

export function getRole(id: number) {
  return http.get<RoleDetailResp>(`/roles/${id}`)
}

export function createRole(data: RoleCreateReq) {
  return http.post<{ id: number }>('/roles', data)
}

export function updateRole({ id, ...data }: RoleUpdateReq) {
  return http.put<void>(`/roles/${id}`, data)
}

export function deleteRole(id: number) {
  return http.delete<void>(`/roles/${id}`)
}

/** 整体替换角色绑定的菜单 */
export function setRoleMenus(id: number, menuIds: number[]) {
  return http.put<void>(`/roles/${id}/menus`, { menuIds })
}
