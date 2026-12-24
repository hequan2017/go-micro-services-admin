/**
 * 接口层的错误约定。单独放在一个文件里，是因为路由守卫也要用到它：
 * request.ts 引用了路由，路由再反过来引用 request.ts 就成了循环依赖。
 */

/** 未登录的业务码。401 已经由请求拦截器统一提示，别的地方不必再提示 */
export const CODE_UNAUTHORIZED = 40100

/** 接口报错时抛出的错误，code 是后端的业务码 */
export class ApiError extends Error {
  constructor(
    public code: number,
    message: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}
