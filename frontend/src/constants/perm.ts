/**
 * 权限码，和后端 backend/api/admin/internal/perm/perm.go 保持一致。
 *
 * 权限码定义在"按钮"类型的菜单上（种子数据见 rpc/system/internal/model/seed.go），
 * 这里只用来控制按钮显示；真正的校验在后端。
 */
export const PERM = {
  user: {
    list: 'system:user:list',
    create: 'system:user:create',
    update: 'system:user:update',
    delete: 'system:user:delete',
    setStatus: 'system:user:status',
    resetPassword: 'system:user:password',
  },
  role: {
    list: 'system:role:list',
    create: 'system:role:create',
    update: 'system:role:update',
    delete: 'system:role:delete',
  },
  menu: {
    list: 'system:menu:list',
    create: 'system:menu:create',
    update: 'system:menu:update',
    delete: 'system:menu:delete',
  },
  article: {
    list: 'example:article:list',
    create: 'example:article:create',
    update: 'example:article:update',
    delete: 'example:article:delete',
  },
  log: {
    list: 'system:log:list',
    clear: 'system:log:clear',
  },
  // 字典类型和字典项共用这几组权限码
  dict: {
    list: 'system:dict:list',
    create: 'system:dict:create',
    update: 'system:dict:update',
    delete: 'system:dict:delete',
  },
} as const
