import axios from 'axios'
import type { AxiosRequestConfig } from 'axios'

import { ApiError, CODE_UNAUTHORIZED } from './error'

import router, { resetDynamicRoutes } from '@/router'
import { useUserStore } from '@/stores/user'
import type { ApiBody } from '@/types'
import { getToken } from '@/utils/auth'

// 说明：request、router、store 三者会互相引用。这里只在拦截器（运行时回调）里用到 router 和 store，
// 不在模块顶层使用，所以循环引用是安全的。

declare module 'axios' {
  export interface AxiosRequestConfig {
    /** 出错时不弹全局提示，交给调用方自己处理 */
    silent?: boolean
  }
}

export { ApiError, CODE_UNAUTHORIZED } from './error'

// 正在因为登录失效跳转登录页。同一时刻的其它 401 不再重复提示和跳转
let redirectingToLogin = false

const instance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
  timeout: 15000,
})

instance.interceptors.request.use((config) => {
  const token = getToken()
  if (token) config.headers.Authorization = `Bearer ${token}`

  // 查询参数里没填的项（空串、null、undefined）不发给后端，避免出现 keyword= 这样的空参数
  if (config.params) {
    config.params = Object.fromEntries(
      Object.entries(config.params).filter(
        ([, value]) => value !== '' && value !== null && value !== undefined,
      ),
    )
  }
  return config
})

instance.interceptors.response.use(
  // 后端统一返回 {code, msg, data}；没有返回体的接口（登出、修改、删除）按成功处理
  (response) =>
    response.data === undefined || response.data === '' ? { code: 0, msg: 'ok' } : response.data,
  (error) => {
    const status: number | undefined = error.response?.status
    const body: ApiBody | undefined = error.response?.data
    const currentRoute = router.currentRoute.value

    // 401：没有 token、token 过期，或者被踢下线了。清掉本地状态并回到登录页，
    // 带上当前地址，方便重新登录后跳回来。
    // 页面上常常同时发出好几个请求，登录失效时会一起收到 401，提示和跳转只做一次
    if (status === 401 && currentRoute.path !== '/login') {
      // 这个请求是用旧 token 发出去的，返回之前用户已经重新登录：当作普通失败处理，
      // 不能把新登录的状态清掉、把人再踢回登录页
      const requestAuth: unknown = error.config?.headers?.Authorization
      const currentToken = getToken()
      if (
        typeof requestAuth === 'string' &&
        currentToken &&
        requestAuth !== `Bearer ${currentToken}`
      ) {
        return Promise.reject(new ApiError(CODE_UNAUTHORIZED, body?.msg ?? '未登录'))
      }

      useUserStore().reset()
      resetDynamicRoutes()
      if (!redirectingToLogin) {
        redirectingToLogin = true
        ElMessage.warning(body?.msg ?? '登录已失效，请重新登录')
        router.push({ path: '/login', query: { redirect: currentRoute.fullPath } }).finally(() => {
          redirectingToLogin = false
        })
      }
      return Promise.reject(new ApiError(CODE_UNAUTHORIZED, body?.msg ?? '未登录'))
    }

    const message =
      body?.msg ??
      (error.code === 'ECONNABORTED'
        ? '请求超时，请稍后重试'
        : status
          ? `服务器异常（HTTP ${status}）`
          : '网络异常，请检查网络连接')
    if (!error.config?.silent) ElMessage.error(message)
    return Promise.reject(new ApiError(body?.code ?? status ?? -1, message))
  },
)

/** 拆出 data；后端出错时 HTTP 状态码不是 2xx，会走上面的错误拦截器，这里的判断只是双保险 */
async function unwrap<T>(promise: Promise<unknown>): Promise<T> {
  const body = (await promise) as ApiBody<T>
  if (body.code !== 0) {
    throw new ApiError(body.code, body.msg)
  }
  return body.data as T
}

export const http = {
  get: <T>(url: string, config?: AxiosRequestConfig) => unwrap<T>(instance.get(url, config)),
  post: <T>(url: string, data?: unknown, config?: AxiosRequestConfig) =>
    unwrap<T>(instance.post(url, data, config)),
  put: <T>(url: string, data?: unknown, config?: AxiosRequestConfig) =>
    unwrap<T>(instance.put(url, data, config)),
  delete: <T>(url: string, config?: AxiosRequestConfig) => unwrap<T>(instance.delete(url, config)),
}
