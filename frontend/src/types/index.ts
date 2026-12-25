/**
 * 与后端 admin-api 的类型一一对应，字段名保持一致。
 * 后端改了接口时，对照 backend/api/admin/internal/types/types.go 同步修改这里。
 */

/** 分页请求参数，page 从 1 开始 */
export interface PageReq {
  page?: number
  pageSize?: number
}

/** 统一响应体：code 为 0 表示成功 */
export interface ApiBody<T = unknown> {
  code: number
  msg: string
  data?: T
}

/** 后端限制的单页最大条数；要一次取完一个不大的列表时用它 */
export const MAX_PAGE_SIZE = 100

/** 分页响应 */
export interface PageResp<T> {
  total: number
  list: T[]
}

/** 通用状态：1 启用，0 禁用 */
export const STATUS = { disabled: 0, enabled: 1 } as const

/** 内置的超级管理员角色编码：拥有全部权限，不受权限码限制 */
export const SUPER_ADMIN_ROLE = 'admin'

// ---------------- 认证 ----------------

export interface LoginReq {
  username: string
  password: string
}

export interface LoginResp {
  token: string
  /** 有效期，秒 */
  expiresIn: number
}

/** 当前登录用户：资料 + 可见的菜单树 + 权限码 */
export interface ProfileResp {
  userId: number
  username: string
  nickname: string
  email: string
  mobile: string
  avatar: string
  /** 角色名称 */
  roles: string[]
  /** 权限码，例如 system:user:create；超级管理员也包含在内 */
  perms: string[]
  /** 超级管理员不受权限码限制 */
  isSuperAdmin: boolean
  menus: Menu[]
}

/** 修改自己的密码。成功后这个用户的全部登录都会失效，要重新登录 */
export interface ChangePasswordReq {
  oldPassword: string
  newPassword: string
}

/** 修改自己的资料。角色和状态只能由管理员改，走用户管理接口 */
export interface UpdateProfileReq {
  nickname: string
  email?: string
  mobile?: string
  avatar?: string
}

// ---------------- 首页 ----------------

/** 首页的统计数字 */
export interface DashboardSummaryResp {
  totalUsers: number
  totalRoles: number
  totalArticles: number
  /** 在线用户：会话还没过期的用户数 */
  onlineUsers: number
}

// ---------------- 菜单 ----------------

/** 菜单类型：1 目录，2 菜单，3 按钮 */
export const MENU_TYPE = { dir: 1, menu: 2, button: 3 } as const
export type MenuType = (typeof MENU_TYPE)[keyof typeof MENU_TYPE]

export interface Menu {
  id: number
  parentId: number
  /** 显示名称 */
  name: string
  /** 路由地址：顶级菜单是绝对路径（/system），子菜单是相对路径（user） */
  path: string
  /** 前端组件路径，对应 src/views 下的文件，例如 system/user/index；目录和按钮为空 */
  component: string
  type: MenuType
  /** 权限码，前后端共用；目录通常为空 */
  permission: string
  /** Element Plus 图标名，例如 User */
  icon: string
  sort: number
  /** 1 显示，0 隐藏 */
  status: number
  createdAt: number
  updatedAt: number
  /** 子菜单；没有下级时后端返回 null */
  children?: Menu[] | null
}

export interface MenuCreateReq {
  parentId?: number
  name: string
  path?: string
  component?: string
  type: MenuType
  permission?: string
  icon?: string
  sort?: number
  status?: number
}

export type MenuUpdateReq = MenuCreateReq & { id: number }

// ---------------- 用户 ----------------

export interface User {
  id: number
  username: string
  nickname: string
  email: string
  mobile: string
  avatar: string
  /** 1 启用，0 禁用 */
  status: number
  remark: string
  roleIds: number[]
  roleNames: string[]
  /** 秒级时间戳 */
  createdAt: number
  updatedAt: number
}

export type UserListReq = PageReq & {
  /** 用户名 / 昵称模糊匹配 */
  keyword?: string
  /** 不传表示不限；1 只看启用，0 只看禁用 */
  status?: number
}

export interface UserCreateReq {
  username: string
  password: string
  nickname: string
  email?: string
  mobile?: string
  avatar?: string
  status?: number
  remark?: string
  roleIds?: number[]
}

/** 修改用户时不包含用户名和密码；启停走单独的接口（PUT /users/:id/status） */
export type UserUpdateReq = Omit<UserCreateReq, 'username' | 'password' | 'status'> & { id: number }

// ---------------- 角色 ----------------

export interface Role {
  id: number
  name: string
  /** 角色编码，唯一；admin 是内置的超级管理员 */
  code: string
  /** 1 启用，0 禁用 */
  status: number
  sort: number
  remark: string
  createdAt: number
  updatedAt: number
}

export type RoleListReq = PageReq & { keyword?: string }

export interface RoleCreateReq {
  name: string
  code: string
  status?: number
  sort?: number
  remark?: string
  /** 绑定的菜单 ID，新增时可以一起指定 */
  menuIds?: number[]
}

export type RoleUpdateReq = Omit<RoleCreateReq, 'menuIds'> & { id: number }

/** 角色详情接口的返回：角色本身，加上它绑定的菜单 ID */
export interface RoleDetailResp {
  role: Role
  menuIds: number[]
}

// ---------------- 示例：文章 ----------------

export interface Article {
  id: number
  title: string
  content: string
  /** 1 发布，0 草稿 */
  status: number
  createdAt: number
  updatedAt: number
}

export type ArticleListReq = PageReq & { keyword?: string }

export interface ArticleCreateReq {
  title: string
  content?: string
  status?: number
}

export type ArticleUpdateReq = ArticleCreateReq & { id: number }

// ---------------- 操作日志 ----------------

/** 一条操作日志：谁在什么时候做了什么、结果如何 */
export interface OperationLog {
  id: number
  /** 登录失败时为 0 */
  userId: number
  username: string
  /** 模块编码，例如 user；中文名称见 MODULE_LABEL */
  module: string
  /** 操作的中文名称，例如 新增用户 */
  name: string
  method: string
  path: string
  /** 脱敏后的请求参数，JSON 文本 */
  params: string
  statusCode: number
  /** 业务码，0 表示成功 */
  code: number
  /** 失败原因 */
  message: string
  clientIp: string
  userAgent: string
  /** 耗时，毫秒 */
  durationMs: number
  /** 秒级时间戳 */
  createdAt: number
}

/** 筛选结果：只看成功的，或只看失败的 */
export const LOG_RESULT = { success: 1, failed: 2 } as const

export type OperationLogListReq = PageReq & {
  /** 用户名模糊匹配 */
  keyword?: string
  module?: string
  result?: number
  /** 秒级时间戳 */
  startTime?: number
  endTime?: number
}

/** 模块编码对应的中文名称，和后端 common/oplog/routes.go 里的模块一致 */
export const MODULE_LABEL: Record<string, string> = {
  auth: '认证',
  user: '用户',
  role: '角色',
  menu: '菜单',
  article: '文章',
  log: '操作日志',
  dict: '字典',
}

// ---------------- 字典 ----------------

/**
 * 内置字典的编码，和后端 rpc/system/internal/model/seed.go 里的 dictSeeds 保持一致。
 * 页面用这些编码取显示名称和样式；字典不存在时有写死的文案兜底
 */
export const DICT_CODE = {
  /** 各个管理页通用的启用 / 停用 */
  normalDisable: 'sys_normal_disable',
  userStatus: 'sys_user_status',
  menuType: 'sys_menu_type',
  /** 操作日志的结果：1 成功，2 失败，和 LOG_RESULT 的取值一致 */
  operationResult: 'sys_operation_result',
  articleStatus: 'sys_article_status',
} as const

/** el-tag 的样式类型，和后端允许的字典项标签样式一致 */
export type TagType = 'primary' | 'success' | 'info' | 'warning' | 'danger'

/** 字典项可以选的显示样式；空字符串表示显示成普通文字 */
export const TAG_TYPES: readonly ('' | TagType)[] = [
  '',
  'primary',
  'success',
  'info',
  'warning',
  'danger',
]

export const TAG_TYPE_LABEL: Record<'' | TagType, string> = {
  '': '普通文字',
  primary: '主要',
  success: '成功',
  info: '信息',
  warning: '警告',
  danger: '危险',
}

/** 字典类型：一组取值的集合，例如"用户状态"。页面按编码取用，编码创建后不能再改 */
export interface DictType {
  id: number
  code: string
  name: string
  /** 1 启用，0 禁用。停用之后 useDict 取不到它 */
  status: number
  remark: string
  /** 这个类型下字典项的数量 */
  itemCount: number
  /** 秒级时间戳 */
  createdAt: number
  updatedAt: number
}

export type DictTypeListReq = PageReq & {
  /** 字典名称 / 编码模糊匹配 */
  keyword?: string
  /** 不传表示不限；1 只看启用，0 只看禁用 */
  status?: number
}

export interface DictTypeCreateReq {
  code: string
  name: string
  status?: number
  remark?: string
}

/** 修改字典类型。编码不能改，所以没有 code */
export type DictTypeUpdateReq = Omit<DictTypeCreateReq, 'code'> & { id: number }

/** 字典项：某个字典类型下的一个取值 */
export interface DictItem {
  id: number
  /** 所属字典类型的编码 */
  typeCode: string
  /** 显示的名称，例如 启用 */
  label: string
  /** 实际存下来的值，例如 1 */
  value: string
  /** 标签样式；空表示显示成普通文字 */
  tagType: string
  sort: number
  /** 1 启用，0 禁用 */
  status: number
  remark: string
  /** 秒级时间戳 */
  createdAt: number
  updatedAt: number
}

export interface DictItemCreateReq {
  typeCode: string
  label: string
  value: string
  tagType?: string
  sort?: number
  status?: number
  remark?: string
}

/** 修改字典项。所属的字典不能换，所以没有 typeCode */
export type DictItemUpdateReq = Omit<DictItemCreateReq, 'typeCode'> & { id: number }

/** 取字典数据的接口返回：字典编码到字典项列表的映射。只有启用的字典和启用的字典项 */
export interface DictDataResp {
  data: Record<string, { list: DictItem[] }>
}
