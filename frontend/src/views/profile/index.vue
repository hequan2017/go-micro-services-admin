<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import type { FormInstance, FormRules } from 'element-plus'

import { changePassword, updateProfile } from '@/api/auth'
import { resetDynamicRoutes } from '@/router'
import { useUserStore } from '@/stores/user'
import type { ChangePasswordReq, UpdateProfileReq } from '@/types'
import { runAction } from '@/utils/feedback'
import {
  MOBILE_MESSAGE,
  MOBILE_PATTERN,
  PASSWORD_MESSAGE,
  PASSWORD_PATTERN,
} from '@/utils/validate'

defineOptions({ name: 'ProfilePage' })

const router = useRouter()
const userStore = useUserStore()

// ---- 基本信息 ----

const infoFormRef = ref<FormInstance>()
const infoLoading = ref(false)
// 进到这个页面前，路由守卫已经取到了用户信息
const infoForm = reactive<UpdateProfileReq>({
  nickname: userStore.profile?.nickname ?? '',
  email: userStore.profile?.email ?? '',
  mobile: userStore.profile?.mobile ?? '',
  avatar: userStore.profile?.avatar ?? '',
})
const infoRules: FormRules<UpdateProfileReq> = {
  nickname: [
    { required: true, message: '请输入昵称', trigger: 'blur' },
    { max: 64, message: '昵称不能超过 64 个字符', trigger: 'blur' },
  ],
  email: [
    { max: 128, message: '邮箱不能超过 128 个字符', trigger: 'blur' },
    { type: 'email', message: '邮箱格式不正确', trigger: 'blur' },
  ],
  mobile: [
    { max: 32, message: '手机号不能超过 32 个字符', trigger: 'blur' },
    { pattern: MOBILE_PATTERN, message: MOBILE_MESSAGE, trigger: 'blur' },
  ],
  avatar: [{ max: 255, message: '头像地址不能超过 255 个字符', trigger: 'blur' }],
}

async function submitInfo() {
  const valid = await infoFormRef.value?.validate().catch(() => false)
  if (!valid) return

  infoLoading.value = true
  try {
    const data = await updateProfile({ ...infoForm })
    // 返回的是完整的用户信息，直接替换本地状态，页头的昵称和头像会跟着变
    userStore.setProfile(data)
    ElMessage.success('资料已更新')
  } catch {
    // 错误提示已经由请求拦截器给出，留在页面上让用户修改后重试
  } finally {
    infoLoading.value = false
  }
}

// ---- 修改密码 ----

interface PasswordForm extends ChangePasswordReq {
  confirmPassword: string
}

const passwordFormRef = ref<FormInstance>()
const passwordLoading = ref(false)
const passwordForm = reactive<PasswordForm>({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
})
const passwordRules: FormRules<PasswordForm> = {
  oldPassword: [{ required: true, message: '请输入旧密码', trigger: 'blur' }],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { pattern: PASSWORD_PATTERN, message: PASSWORD_MESSAGE, trigger: 'blur' },
    {
      validator: (_rule, value: string, callback) => {
        if (value && value === passwordForm.oldPassword) {
          return callback(new Error('新密码不能和旧密码相同'))
        }
        callback()
      },
      trigger: 'blur',
    },
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    {
      validator: (_rule, value: string, callback) => {
        if (value !== passwordForm.newPassword) return callback(new Error('两次输入的密码不一致'))
        callback()
      },
      trigger: 'blur',
    },
  ],
}

async function submitPassword() {
  const valid = await passwordFormRef.value?.validate().catch(() => false)
  if (!valid) return

  passwordLoading.value = true
  try {
    const ok = await runAction(
      () =>
        changePassword({
          oldPassword: passwordForm.oldPassword,
          newPassword: passwordForm.newPassword,
        }),
      '密码已修改，请重新登录',
    )
    if (!ok) return
    // 后端已经让这个用户的全部登录失效，当前这个也一样。清掉本地状态回到登录页，
    // 留着的话下一个请求会收到 401，被拦截器再踢出去一次
    userStore.reset()
    resetDynamicRoutes()
    await router.replace('/login')
  } finally {
    passwordLoading.value = false
  }
}
</script>

<template>
  <el-row :gutter="16">
    <el-col :xs="24" :md="12">
      <el-card shadow="never" header="基本信息">
        <el-form
          ref="infoFormRef"
          :model="infoForm"
          :rules="infoRules"
          label-width="96px"
          @submit.prevent="submitInfo"
        >
          <el-form-item label="用户名">
            <el-input :model-value="userStore.profile?.username" disabled />
          </el-form-item>
          <el-form-item label="角色">
            <el-tag v-for="role in userStore.profile?.roles" :key="role" effect="plain">
              {{ role }}
            </el-tag>
            <span class="profile-hint">角色由管理员分配</span>
          </el-form-item>
          <el-form-item label="昵称" prop="nickname">
            <el-input v-model="infoForm.nickname" maxlength="64" />
          </el-form-item>
          <el-form-item label="邮箱" prop="email">
            <el-input v-model="infoForm.email" maxlength="128" placeholder="选填" />
          </el-form-item>
          <el-form-item label="手机号" prop="mobile">
            <el-input v-model="infoForm.mobile" maxlength="32" placeholder="选填" />
          </el-form-item>
          <el-form-item label="头像" prop="avatar">
            <el-input v-model="infoForm.avatar" maxlength="255" placeholder="图片地址，选填">
              <template v-if="infoForm.avatar" #append>
                <el-avatar :size="24" :src="infoForm.avatar" />
              </template>
            </el-input>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" native-type="submit" :loading="infoLoading"
              >保存修改</el-button
            >
          </el-form-item>
        </el-form>
      </el-card>
    </el-col>

    <el-col :xs="24" :md="12">
      <el-card shadow="never" header="修改密码">
        <el-alert
          type="info"
          :closable="false"
          show-icon
          title="修改成功后需要重新登录，其它设备上的登录也会一起失效"
          class="profile-tip"
        />
        <el-form
          ref="passwordFormRef"
          :model="passwordForm"
          :rules="passwordRules"
          label-width="96px"
          @submit.prevent="submitPassword"
        >
          <el-form-item label="旧密码" prop="oldPassword">
            <el-input
              v-model="passwordForm.oldPassword"
              type="password"
              autocomplete="current-password"
              show-password
            />
          </el-form-item>
          <el-form-item label="新密码" prop="newPassword">
            <el-input
              v-model="passwordForm.newPassword"
              type="password"
              autocomplete="new-password"
              show-password
            />
          </el-form-item>
          <el-form-item label="确认新密码" prop="confirmPassword">
            <el-input
              v-model="passwordForm.confirmPassword"
              type="password"
              autocomplete="new-password"
              show-password
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" native-type="submit" :loading="passwordLoading">
              修改密码
            </el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </el-col>
  </el-row>
</template>

<style scoped>
.profile-hint {
  margin-left: 8px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.profile-tip {
  margin-bottom: 16px;
}
</style>
