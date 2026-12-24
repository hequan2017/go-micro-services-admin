<script setup lang="ts">
import { RouterView } from 'vue-router'

import AppHeader from './components/AppHeader.vue'
import SidebarMenu from './components/SidebarMenu.vue'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
const appTitle = import.meta.env.VITE_APP_TITLE
</script>

<template>
  <el-container class="layout">
    <el-aside
      class="layout-aside"
      :width="
        appStore.sidebarCollapsed
          ? 'var(--app-sidebar-collapsed-width)'
          : 'var(--app-sidebar-width)'
      "
    >
      <RouterLink to="/" class="layout-logo">
        <img src="/favicon.svg" alt="" class="layout-logo-img" />
        <span v-show="!appStore.sidebarCollapsed" class="layout-logo-text">{{ appTitle }}</span>
      </RouterLink>
      <el-scrollbar class="layout-menu">
        <SidebarMenu :collapse="appStore.sidebarCollapsed" />
      </el-scrollbar>
    </el-aside>

    <el-container class="layout-body">
      <el-header class="layout-header">
        <AppHeader />
      </el-header>
      <el-main class="layout-main">
        <RouterView />
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped>
.layout {
  height: 100%;
}

.layout-aside {
  display: flex;
  flex-direction: column;
  background-color: #001529;
  transition: width 0.2s;
  overflow: hidden;
}

.layout-logo {
  display: flex;
  align-items: center;
  gap: 10px;
  height: var(--app-header-height);
  padding: 0 16px;
  color: #fff;
  font-size: 16px;
  font-weight: 600;
  text-decoration: none;
  white-space: nowrap;
}

.layout-logo-img {
  flex-shrink: 0;
  width: 28px;
  height: 28px;
}

.layout-menu {
  flex: 1;
}

.layout-body {
  flex-direction: column;
}

.layout-header {
  display: flex;
  align-items: center;
  height: var(--app-header-height);
  padding: 0 16px;
  background-color: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-light);
}

.layout-main {
  padding: 16px;
  background-color: var(--el-bg-color-page);
}
</style>
