<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowDown, Expand, Fold, Moon, Sunny } from '@element-plus/icons-vue'

import { resetDynamicRoutes } from '@/router'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const userStore = useUserStore()

// 面包屑取当前路径上带标题的路由记录，也就是侧边栏里点进来的那几级
const breadcrumbs = computed(() => route.matched.filter((item) => item.meta.title))

const displayName = computed(() => userStore.profile?.nickname || userStore.profile?.username || '')
// 没有设置头像时用昵称的首字代替
const avatarText = computed(() => displayName.value.charAt(0).toUpperCase())

function handleCommand(command: string) {
  if (command === 'profile') {
    router.push('/profile')
    return
  }
  if (command === 'logout') void logout()
}

async function logout() {
  try {
    await ElMessageBox.confirm('确定要退出登录吗？', '提示', {
      type: 'warning',
      confirmButtonText: '退出登录',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  await userStore.logout()
  // 菜单是每个用户自己的，退出后要把动态注册的路由清掉
  resetDynamicRoutes()
  router.push('/login')
}
</script>

<template>
  <el-button
    text
    class="header-trigger"
    :icon="appStore.sidebarCollapsed ? Expand : Fold"
    @click="appStore.toggleSidebar()"
  />

  <el-breadcrumb class="header-breadcrumb" separator="/">
    <el-breadcrumb-item v-for="item in breadcrumbs" :key="item.path">
      {{ item.meta.title }}
    </el-breadcrumb-item>
  </el-breadcrumb>

  <div class="header-right">
    <el-switch
      class="header-dark"
      :model-value="appStore.dark"
      :active-icon="Moon"
      :inactive-icon="Sunny"
      inline-prompt
      @change="appStore.toggleDark()"
    />
    <el-dropdown trigger="click" @command="handleCommand">
      <span class="header-user">
        <el-avatar :size="30" class="header-avatar" :src="userStore.profile?.avatar">
          {{ avatarText }}
        </el-avatar>
        <span class="header-user-name">{{ displayName }}</span>
        <el-icon class="header-user-arrow"><ArrowDown /></el-icon>
      </span>
      <template #dropdown>
        <el-dropdown-menu>
          <el-dropdown-item disabled>
            <span class="header-user-roles">{{ userStore.profile?.roles.join(' / ') }}</span>
          </el-dropdown-item>
          <el-dropdown-item command="profile">个人中心</el-dropdown-item>
          <el-dropdown-item divided command="logout">退出登录</el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
  </div>
</template>

<style scoped>
.header-trigger {
  margin-right: 12px;
}

.header-breadcrumb {
  flex: 1;
  line-height: var(--el-header-height);
}

.header-right {
  display: flex;
  align-items: center;
  gap: 20px;
}

.header-user {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  color: var(--el-text-color-regular);
  outline: none;
}

.header-avatar {
  background-color: var(--el-color-primary);
  font-weight: 600;
}

.header-user-arrow {
  font-size: 12px;
}
</style>
