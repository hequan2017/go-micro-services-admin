<script setup lang="ts">
import { useRouter } from 'vue-router'

import { resetDynamicRoutes } from '@/router'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()

async function handleLogout() {
  await userStore.logout()
  resetDynamicRoutes()
  router.push('/login')
}
</script>

<template>
  <div class="error-page">
    <el-result
      icon="warning"
      title="403"
      sub-title="没有权限访问这个页面。如果这是误判，请联系管理员给当前账号分配对应的角色或菜单"
    >
      <template #extra>
        <el-button @click="router.back()">返回上一页</el-button>
        <el-button type="primary" @click="handleLogout">退出登录</el-button>
      </template>
    </el-result>
  </div>
</template>

<style scoped>
.error-page {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  background-color: var(--el-bg-color-page);
}
</style>
