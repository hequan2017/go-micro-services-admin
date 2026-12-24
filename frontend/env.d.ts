/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** 接口基础路径 */
  readonly VITE_API_BASE_URL: string
  /** 系统名称，显示在标题和侧边栏 */
  readonly VITE_APP_TITLE: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
