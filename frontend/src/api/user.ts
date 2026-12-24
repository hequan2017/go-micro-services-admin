import { http } from './request'
import type { PageResp, User, UserCreateReq, UserListReq, UserUpdateReq } from '@/types'

export function listUsers(params: UserListReq) {
  return http.get<PageResp<User>>('/users', { params })
}

export function getUser(id: number) {
  return http.get<{ user: User }>(`/users/${id}`)
}

export function createUser(data: UserCreateReq) {
  return http.post<{ id: number }>('/users', data)
}

export function updateUser({ id, ...data }: UserUpdateReq) {
  return http.put<void>(`/users/${id}`, data)
}

export function deleteUser(id: number) {
  return http.delete<void>(`/users/${id}`)
}

export function setUserStatus(id: number, status: number) {
  return http.put<void>(`/users/${id}/status`, { status })
}

/** 管理员重置用户密码，重置后该用户会立即下线 */
export function resetUserPassword(id: number, password: string) {
  return http.put<void>(`/users/${id}/password`, { password })
}
