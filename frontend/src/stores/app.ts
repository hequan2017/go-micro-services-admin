import { ref, watch, watchEffect } from 'vue'
import { defineStore } from 'pinia'

const SIDEBAR_KEY = 'goms-sidebar-collapsed'
const DARK_KEY = 'goms-dark'

function readFlag(key: string) {
  return localStorage.getItem(key) === '1'
}

/** 界面偏好：侧边栏折叠、暗色模式，都会记在本地 */
export const useAppStore = defineStore('app', () => {
  const sidebarCollapsed = ref(readFlag(SIDEBAR_KEY))
  const dark = ref(readFlag(DARK_KEY))

  // Element Plus 的暗色模式靠 html 上的 dark 类切换
  watchEffect(() => {
    document.documentElement.classList.toggle('dark', dark.value)
    localStorage.setItem(DARK_KEY, dark.value ? '1' : '0')
  })
  watch(sidebarCollapsed, (value) => localStorage.setItem(SIDEBAR_KEY, value ? '1' : '0'))

  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  function toggleDark() {
    dark.value = !dark.value
  }

  return { sidebarCollapsed, dark, toggleSidebar, toggleDark }
})
