<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'

import SidebarMenuItem from './SidebarMenuItem.vue'
import { STATUS } from '@/types'
import { useUserStore } from '@/stores/user'

defineProps<{
  collapse: boolean
}>()

const route = useRoute()
const userStore = useUserStore()

// 被隐藏（status = 0）的菜单不出现在侧边栏里
const visibleMenus = computed(() =>
  userStore.menus.filter((menu) => menu.status === STATUS.enabled),
)
</script>

<template>
  <el-menu
    class="sidebar-menu"
    :default-active="route.path"
    :collapse="collapse"
    collapse-width="64px"
    :collapse-transition="false"
    unique-opened
    router
    background-color="#001529"
    text-color="rgba(255, 255, 255, 0.68)"
    active-text-color="#ffffff"
  >
    <SidebarMenuItem v-for="menu in visibleMenus" :key="menu.id" :menu="menu" />
  </el-menu>
</template>

<style scoped>
.sidebar-menu:not(.el-menu--collapse) {
  width: var(--app-sidebar-width);
}

/* 当前页面的菜单项高亮成主题色 */
.sidebar-menu :deep(.el-menu-item.is-active) {
  background-color: var(--el-color-primary);
}
</style>
