import type { Directive } from 'vue'

import { useUserStore } from '@/stores/user'

/**
 * v-perm：当前用户没有对应权限码时，把元素从页面上移除。
 *
 *   <el-button v-perm="'system:user:create'">新增</el-button>
 *   <el-button v-perm="['system:user:update', 'system:user:create']">...</el-button>
 *
 * 只是隐藏按钮，真正的权限校验在后端。
 */
export const permissionDirective: Directive<HTMLElement, string | string[]> = {
  mounted(el, binding) {
    if (useUserStore().hasPerm(binding.value)) return
    el.parentNode?.removeChild(el)
  },
}
