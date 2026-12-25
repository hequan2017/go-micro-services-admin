import { http } from './request'
import type { ChangePasswordReq, LoginReq, LoginResp, ProfileResp, UpdateProfileReq } from '@/types'

export function login(data: LoginReq) {
  return http.post<LoginResp>('/auth/login', data)
}

export function logout() {
  return http.post<void>('/auth/logout')
}

/** 当前登录用户的资料、菜单树和权限码 */
export function getProfile() {
  return http.get<ProfileResp>('/auth/profile', { silent: true })
}

/** 修改自己的资料，返回更新后的完整用户信息 */
export function updateProfile(data: UpdateProfileReq) {
  return http.put<ProfileResp>('/auth/profile', data)
}

/** 修改自己的密码。成功后这个用户的全部登录都会失效，要重新登录 */
export function changePassword(data: ChangePasswordReq) {
  return http.put<void>('/auth/password', data)
}
