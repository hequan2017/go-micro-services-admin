import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import * as authApi from '@/api/auth'
import type { LoginReq, ProfileResp } from '@/types'
import { getToken, removeToken, setToken } from '@/utils/auth'

export const useUserStore = defineStore('user', () => {
  const token = ref(getToken())
  const profile = ref<ProfileResp | null>(null)

  /** 是否已经取到用户信息（登录后第一次进入页面前为 false） */
  const loaded = computed(() => profile.value !== null)
  const menus = computed(() => profile.value?.menus ?? [])

  const perms = computed(() => new Set(profile.value?.perms ?? []))

  /** 是否拥有权限码；传数组时拥有其中任意一个即可。超级管理员恒为 true */
  function hasPerm(code: string | string[]) {
    if (profile.value?.isSuperAdmin) return true
    return (Array.isArray(code) ? code : [code]).some((item) => perms.value.has(item))
  }

  async function login(payload: LoginReq) {
    const data = await authApi.login(payload)
    token.value = data.token
    setToken(data.token)
  }

  async function fetchProfile() {
    profile.value = await authApi.getProfile()
  }

  /** 用接口返回的用户信息替换本地状态，修改自己的资料后调用 */
  function setProfile(data: ProfileResp) {
    profile.value = data
  }

  /** 主动登出：通知后端作废 token，再清掉本地状态 */
  async function logout() {
    try {
      if (token.value) await authApi.logout()
    } catch {
      // 后端没连上时 token 作废不了，只能等它过期。错误提示已经由请求拦截器给出；
      // 这里不把错误抛出去，调用方才能接着清掉本地状态并回到登录页
    } finally {
      reset()
    }
  }

  /** 只清本地状态，不请求后端。token 已经失效（401）时走这里 */
  function reset() {
    token.value = ''
    profile.value = null
    removeToken()
  }

  return {
    token,
    profile,
    loaded,
    menus,
    hasPerm,
    login,
    fetchProfile,
    setProfile,
    logout,
    reset,
  }
})
