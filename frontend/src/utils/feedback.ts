/**
 * 列表页里增删改的通用反馈。
 * 这些函数都不会抛错：失败时错误提示已经由请求拦截器给出，这里只返回结果。
 */

/** 确认框：点"确定"返回 true，取消或关闭返回 false */
export async function confirmAction(message: string, title = '提示') {
  try {
    await ElMessageBox.confirm(message, title, {
      type: 'warning',
      confirmButtonText: '确定',
      cancelButtonText: '取消',
    })
    return true
  } catch {
    return false
  }
}

/** 删除确认：确定按钮用危险色，避免误点 */
export async function confirmDelete(message: string, title = '删除确认') {
  try {
    await ElMessageBox.confirm(message, title, {
      type: 'warning',
      confirmButtonText: '删除',
      confirmButtonClass: 'el-button--danger',
      cancelButtonText: '取消',
    })
    return true
  } catch {
    return false
  }
}

/** 执行一个修改类操作，成功时给出提示并返回 true，失败时返回 false */
export async function runAction(action: () => Promise<unknown>, successMessage: string) {
  try {
    await action()
    ElMessage.success(successMessage)
    return true
  } catch {
    return false
  }
}
