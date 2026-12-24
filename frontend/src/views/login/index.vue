<script setup lang="ts">
import { Lock, User } from '@element-plus/icons-vue'
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { FormInstance, FormRules } from 'element-plus'

import { useUserStore } from '@/stores/user'
import type { LoginReq } from '@/types'

defineOptions({ name: 'LoginPage' })

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

const appTitle = import.meta.env.VITE_APP_TITLE
const formRef = ref<FormInstance>()
const loading = ref(false)
const form = reactive<LoginReq>({ username: '', password: '' })
const rules: FormRules<LoginReq> = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

// 种子数据里的两个账号，点击后自动填入，方便克隆下来直接体验；正式项目删掉这块即可
const demoAccounts = [
  { label: '超级管理员', username: 'admin', password: '123456' },
  { label: '只读演示', username: 'demo', password: '123456' },
]

function fillAccount(account: (typeof demoAccounts)[number]) {
  form.username = account.username
  form.password = account.password
  formRef.value?.clearValidate()
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    await userStore.login(form)
    // 被登出时会带上 redirect，重新登录后回到原来的页面
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await router.replace(redirect)
  } catch {
    // 错误提示已经由请求拦截器给出，留在登录页让用户重试
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login">
    <el-card class="login-card" shadow="always">
      <div class="login-head">
        <img src="/favicon.svg" alt="" class="login-logo" />
        <div>
          <h1 class="login-title">{{ appTitle }}</h1>
          <p class="login-subtitle">Vue 3 + Element Plus + go-zero 微服务后台模板</p>
        </div>
      </div>

      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        size="large"
        @submit.prevent="handleSubmit"
      >
        <el-form-item prop="username">
          <el-input
            v-model="form.username"
            placeholder="用户名"
            autocomplete="username"
            :prefix-icon="User"
          />
        </el-form-item>
        <el-form-item prop="password">
          <el-input
            v-model="form.password"
            type="password"
            placeholder="密码"
            autocomplete="current-password"
            :prefix-icon="Lock"
            show-password
          />
        </el-form-item>
        <el-button class="login-submit" type="primary" native-type="submit" :loading="loading">
          登录
        </el-button>
      </el-form>

      <div class="login-demo">
        <span class="login-demo-label">演示账号</span>
        <el-button
          v-for="item in demoAccounts"
          :key="item.username"
          link
          type="primary"
          @click="fillAccount(item)"
        >
          {{ item.label }}（{{ item.username }}）
        </el-button>
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.login {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  background:
    radial-gradient(circle at 20% 20%, var(--el-color-primary-light-7), transparent 45%),
    radial-gradient(circle at 80% 80%, var(--el-color-primary-light-9), transparent 45%),
    var(--el-bg-color-page);
}

.login-card {
  width: 400px;
  border: none;
  border-radius: 10px;
}

.login-head {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 24px;
}

.login-logo {
  width: 44px;
  height: 44px;
}

.login-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.login-subtitle {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.login-submit {
  width: 100%;
}

.login-demo {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 16px;
  font-size: 13px;
}

.login-demo-label {
  color: var(--el-text-color-secondary);
}
</style>
