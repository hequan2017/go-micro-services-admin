import { http } from './request'
import type { LoginReq, LoginResp, ProfileResp } from '@/types'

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
