<script setup lang="ts">
import { computed } from 'vue'
import { Lock, Monitor, Pointer, SetUp } from '@element-plus/icons-vue'

import { useUserStore } from '@/stores/user'

const userStore = useUserStore()

const nickname = computed(() => userStore.profile?.nickname || userStore.profile?.username || '')
// toLocaleDateString 给出的是"2026年12月24日星期四"，在星期前补一个空格
const today = new Date()
  .toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    weekday: 'long',
  })
  .replace(/日(星期)/, '日 $1')

// 模板自带的功能，方便第一次打开时知道从哪里看起
const features = [
  {
    icon: Monitor,
    title: '微服务架构',
    description: 'REST 入口 + gRPC 服务，通过 Nacos 注册与发现',
  },
  { icon: Lock, title: '登录与权限', description: 'JWT + Redis 会话，权限码控制到按钮' },
  { icon: SetUp, title: '代码生成', description: 'goctl 根据 api / proto 生成骨架，只写业务逻辑' },
  { icon: Pointer, title: '动态菜单', description: '菜单在后台配置，前端按菜单树自动注册路由' },
]
</script>

<template>
  <div>
    <el-card shadow="never" class="welcome">
      <div class="welcome-title">你好，{{ nickname }}</div>
      <div class="welcome-sub">{{ today }}，欢迎回来</div>
      <div class="welcome-roles">
        <el-tag v-for="role in userStore.profile?.roles" :key="role" effect="plain">{{
          role
        }}</el-tag>
      </div>
    </el-card>

    <el-row :gutter="16">
      <el-col v-for="item in features" :key="item.title" :xs="24" :sm="12" :lg="6">
        <el-card shadow="hover" class="feature">
          <el-icon :size="28" class="feature-icon">
            <component :is="item.icon" />
          </el-icon>
          <div class="feature-title">{{ item.title }}</div>
          <div class="feature-desc">{{ item.description }}</div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<style scoped>
.welcome {
  margin-bottom: 16px;
}

.welcome-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.welcome-sub {
  margin-top: 8px;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.welcome-roles {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
}

.feature {
  margin-bottom: 16px;
  text-align: center;
}

.feature-icon {
  color: var(--el-color-primary);
}

.feature-title {
  margin-top: 12px;
  font-size: 16px;
  font-weight: 600;
}

.feature-desc {
  margin-top: 8px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}
</style>
