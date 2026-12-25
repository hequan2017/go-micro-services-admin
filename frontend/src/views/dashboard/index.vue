<script setup lang="ts">
import {
  Avatar,
  Connection,
  Document,
  Lock,
  Monitor,
  Pointer,
  SetUp,
  User,
} from '@element-plus/icons-vue'
import { computed, onMounted, ref } from 'vue'

import { getSummary } from '@/api/dashboard'
import { useUserStore } from '@/stores/user'
import type { DashboardSummaryResp } from '@/types'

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

// ---- 统计 ----

const stats = ref<DashboardSummaryResp | null>(null)
const statsLoading = ref(false)
// 最近一次加载失败的原因。有值时在数字下面显示一行，并给出重试按钮
const statsError = ref('')

const statItems = computed(() => [
  { label: '用户总数', icon: User, value: stats.value?.totalUsers },
  { label: '角色总数', icon: Avatar, value: stats.value?.totalRoles },
  { label: '文章总数', icon: Document, value: stats.value?.totalArticles },
  // 在线 = 会话还没过期。没点退出就关掉页面的人，要等到 token 过期后才不再计入
  { label: '在线用户', icon: Connection, value: stats.value?.onlineUsers },
])

async function loadStats() {
  statsLoading.value = true
  statsError.value = ''
  try {
    stats.value = await getSummary()
  } catch (error) {
    // 加载失败时保留上一次的数字。错误提示已经由请求拦截器给出，这里只留一行说明和重试按钮
    statsError.value = error instanceof Error ? error.message : '请稍后重试'
  } finally {
    statsLoading.value = false
  }
}

onMounted(loadStats)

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

    <el-row v-loading="statsLoading" :gutter="16" class="stats">
      <el-col v-for="item in statItems" :key="item.label" :xs="12" :sm="12" :lg="6">
        <el-card shadow="hover" class="stat">
          <div class="stat-icon">
            <el-icon :size="24"><component :is="item.icon" /></el-icon>
          </div>
          <div>
            <div class="stat-value">{{ item.value?.toLocaleString('zh-CN') ?? '—' }}</div>
            <div class="stat-label">{{ item.label }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>
    <el-alert v-if="statsError" type="error" :closable="false" show-icon class="stats-error">
      <span>统计数字加载失败：{{ statsError }}</span>
      <el-button link type="primary" class="stats-retry" @click="loadStats">重试</el-button>
    </el-alert>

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

.stats {
  margin-bottom: 16px;
}

.stat :deep(.el-card__body) {
  display: flex;
  align-items: center;
  gap: 16px;
}

.stat-icon {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: 10px;
  color: var(--el-color-primary);
  background-color: var(--el-color-primary-light-9);
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--el-text-color-primary);
}

.stat-label {
  margin-top: 4px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.stats-error {
  margin-bottom: 16px;
}

.stats-retry {
  margin-left: 8px;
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
