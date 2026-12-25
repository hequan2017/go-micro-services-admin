<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { Plus, Refresh, Search } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'

import { listRoles } from '@/api/role'
import {
  createUser,
  deleteUser,
  listUsers,
  resetUserPassword,
  setUserStatus,
  updateUser,
} from '@/api/user'
import { PERM } from '@/constants/perm'
import { useDictOptions } from '@/composables/useDict'
import { useList } from '@/composables/useList'
import { useUserStore } from '@/stores/user'
import { DICT_CODE, MAX_PAGE_SIZE, STATUS, SUPER_ADMIN_ROLE } from '@/types'
import type { Role, User, UserCreateReq, UserListReq, UserUpdateReq } from '@/types'
import { formatDateTime } from '@/utils/format'
import { confirmAction, confirmDelete, runAction } from '@/utils/feedback'
import {
  MOBILE_MESSAGE,
  MOBILE_PATTERN,
  PASSWORD_MESSAGE,
  PASSWORD_PATTERN,
} from '@/utils/validate'

const userStore = useUserStore()

const { list, total, loading, page, pageSize, filters, load, search, resetFilters } = useList<
  User,
  UserListReq
>(listUsers, { keyword: '' })

// 状态筛选项的名称取字典，字典里没有时用写死的"启用 / 禁用"
const statusOptions = useDictOptions(DICT_CODE.userStatus, [
  { label: '启用', value: STATUS.enabled },
  { label: '禁用', value: STATUS.disabled },
])

// ---- 角色下拉 ----

// 只有能新增、修改用户的人才需要角色列表；后端对这个组合放开了角色列表接口
const canEdit = computed(() => userStore.hasPerm([PERM.user.create, PERM.user.update]))
const roleOptions = ref<Role[]>([])

async function loadRoleOptions() {
  if (!canEdit.value) return
  try {
    const data = await listRoles({ page: 1, pageSize: MAX_PAGE_SIZE })
    roleOptions.value = data.list
  } catch {
    // 拿不到角色列表时下拉是空的，不影响其它操作；错误提示已经给出
  }
}
void loadRoleOptions()

// ---- 列表操作 ----

const isSelf = (row: User) => row.id === userStore.profile?.userId

// 一点操作权限都没有时（比如只读账号），"操作"这一列整个不显示
const showActions = computed(() =>
  userStore.hasPerm([
    PERM.user.update,
    PERM.user.resetPassword,
    PERM.user.delete,
    PERM.user.setStatus,
  ]),
)

/** el-switch 的 before-change：确认后再调用接口。显示状态跟着 row.status 走，所以总是返回 false */
async function beforeStatusChange(row: User) {
  const next = row.status === STATUS.enabled ? STATUS.disabled : STATUS.enabled
  const action = next === STATUS.enabled ? '启用' : '禁用'
  if (!(await confirmAction(`确定要${action}用户「${row.username}」吗？`))) return false
  if (await runAction(() => setUserStatus(row.id, next), `${action}成功`)) row.status = next
  return false
}

async function handleResetPassword(row: User) {
  let password = ''
  try {
    const result = await ElMessageBox.prompt(
      `请输入用户「${row.username}」的新密码，重置后该用户会立即下线。`,
      '重置密码',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        inputType: 'password',
        inputPattern: PASSWORD_PATTERN,
        inputErrorMessage: PASSWORD_MESSAGE,
      },
    )
    password = result.value
  } catch {
    return
  }
  await runAction(() => resetUserPassword(row.id, password), '密码已重置')
}

async function handleDelete(row: User) {
  if (!(await confirmDelete(`确定要删除用户「${row.username}」吗？删除后不可恢复。`))) return
  if (await runAction(() => deleteUser(row.id), '删除成功')) load()
}

// ---- 新增 / 修改 ----

interface UserForm {
  id: number
  username: string
  password: string
  nickname: string
  email: string
  mobile: string
  status: number
  remark: string
  roleIds: number[]
}

function emptyForm(): UserForm {
  return {
    id: 0,
    username: '',
    password: '',
    nickname: '',
    email: '',
    mobile: '',
    status: STATUS.enabled,
    remark: '',
    roleIds: [],
  }
}

const formRef = ref<FormInstance>()
const saving = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const dialogTitle = computed(() => (isEdit.value ? '修改用户' : '新增用户'))
const form = reactive<UserForm>(emptyForm())

// 校验规则和后端 rpc/system/internal/logic/system/validate.go 保持一致
const rules: FormRules<UserForm> = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    {
      pattern: /^[a-zA-Z0-9_]{3,32}$/,
      message: '3 到 32 位，只能是字母、数字或下划线',
      trigger: 'blur',
    },
  ],
  password: [
    {
      validator: (_rule, value: string, callback) => {
        if (isEdit.value || PASSWORD_PATTERN.test(value)) return callback()
        callback(new Error(PASSWORD_MESSAGE))
      },
      trigger: 'blur',
    },
  ],
  nickname: [{ required: true, message: '请输入昵称', trigger: 'blur' }],
  roleIds: [{ type: 'array', required: true, min: 1, message: '请选择角色', trigger: 'change' }],
  email: [{ type: 'email', message: '邮箱格式不正确', trigger: 'blur' }],
  mobile: [{ pattern: MOBILE_PATTERN, message: MOBILE_MESSAGE, trigger: 'blur' }],
}

function openCreate() {
  isEdit.value = false
  Object.assign(form, emptyForm())
  dialogVisible.value = true
}

/** 已禁用的角色不能选；超级管理员角色只有超级管理员自己才能分配（后端也是这么限制的） */
function isRoleDisabled(role: Role) {
  if (role.status === STATUS.disabled) return true
  return role.code === SUPER_ADMIN_ROLE && !userStore.profile?.isSuperAdmin
}

function openEdit(row: User) {
  isEdit.value = true
  Object.assign(form, emptyForm(), {
    id: row.id,
    username: row.username,
    nickname: row.nickname,
    email: row.email,
    mobile: row.mobile,
    status: row.status,
    remark: row.remark,
    roleIds: [...row.roleIds],
  })
  dialogVisible.value = true
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  // 修改时不传用户名、密码和状态；启停走列表上的开关，那个接口有自己的权限。新增时不传 id
  const payload = {
    nickname: form.nickname,
    email: form.email,
    mobile: form.mobile,
    remark: form.remark,
    roleIds: form.roleIds,
  }
  const action = isEdit.value
    ? () => updateUser({ id: form.id, ...payload } satisfies UserUpdateReq)
    : () =>
        createUser({
          username: form.username,
          password: form.password,
          status: form.status,
          ...payload,
        } satisfies UserCreateReq)

  saving.value = true
  const ok = await runAction(action, isEdit.value ? '修改成功' : '新增成功')
  saving.value = false
  // 失败时保留弹窗和已填的内容，让用户改完再提交
  if (!ok) return
  dialogVisible.value = false
  load()
}
</script>

<template>
  <el-card shadow="never">
    <!-- 搜索：回车或点"查询"都会回到第一页重新查询 -->
    <el-form class="search-form" inline :model="filters" @submit.prevent="search">
      <el-form-item label="关键词">
        <el-input
          v-model="filters.keyword"
          placeholder="用户名 / 昵称"
          clearable
          style="width: 200px"
        />
      </el-form-item>
      <el-form-item label="状态">
        <el-select v-model="filters.status" placeholder="全部" clearable style="width: 120px">
          <el-option
            v-for="item in statusOptions"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" native-type="submit">查询</el-button>
        <el-button :icon="Refresh" @click="resetFilters">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="table-toolbar">
      <span>共 {{ total }} 个用户</span>
      <el-button v-perm="PERM.user.create" type="primary" :icon="Plus" @click="openCreate">
        新增用户
      </el-button>
    </div>

    <el-table v-loading="loading" :data="list" row-key="id">
      <el-table-column prop="username" label="用户名" min-width="120" />
      <el-table-column prop="nickname" label="昵称" min-width="120" />
      <el-table-column label="角色" min-width="180">
        <template #default="{ row }">
          <el-tag v-for="name in row.roleNames" :key="name" size="small" class="tag-gap">
            {{ name }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="90" align="center">
        <template #default="{ row }">
          <el-switch
            :model-value="row.status === STATUS.enabled"
            :disabled="isSelf(row as User) || !userStore.hasPerm(PERM.user.setStatus)"
            :before-change="() => beforeStatusChange(row as User)"
          />
        </template>
      </el-table-column>
      <el-table-column label="备注" prop="remark" min-width="140" show-overflow-tooltip />
      <el-table-column label="创建时间" width="170">
        <template #default="{ row }">{{ formatDateTime(row.createdAt) }}</template>
      </el-table-column>
      <el-table-column v-if="showActions" label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <div class="table-actions">
            <el-button v-perm="PERM.user.update" link type="primary" @click="openEdit(row as User)">
              修改
            </el-button>
            <el-button
              v-if="!isSelf(row as User)"
              v-perm="PERM.user.resetPassword"
              link
              type="primary"
              @click="handleResetPassword(row as User)"
            >
              重置密码
            </el-button>
            <el-button
              v-if="!isSelf(row as User)"
              v-perm="PERM.user.delete"
              link
              type="danger"
              @click="handleDelete(row as User)"
            >
              删除
            </el-button>
          </div>
        </template>
      </el-table-column>
    </el-table>

    <AppPagination v-model:page="page" v-model:page-size="pageSize" :total="total" />

    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="520px" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px">
        <el-form-item label="用户名" prop="username">
          <el-input
            v-model="form.username"
            :disabled="isEdit"
            maxlength="32"
            placeholder="登录时使用"
            autocomplete="username"
          />
        </el-form-item>
        <el-form-item v-if="!isEdit" label="密码" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            show-password
            maxlength="32"
            placeholder="至少 6 位"
            autocomplete="new-password"
          />
        </el-form-item>
        <el-form-item label="昵称" prop="nickname">
          <el-input v-model="form.nickname" maxlength="32" />
        </el-form-item>
        <el-form-item label="角色" prop="roleIds">
          <el-select v-model="form.roleIds" multiple placeholder="请选择角色" style="width: 100%">
            <el-option
              v-for="role in roleOptions"
              :key="role.id"
              :label="role.name"
              :value="role.id"
              :disabled="isRoleDisabled(role)"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="form.email" maxlength="64" />
        </el-form-item>
        <el-form-item label="手机号" prop="mobile">
          <el-input v-model="form.mobile" maxlength="20" />
        </el-form-item>
        <!-- 状态只在新增时能选。修改接口不改状态，启停走列表上的开关，那个接口有单独的权限 -->
        <el-form-item v-if="!isEdit" label="状态" prop="status">
          <el-radio-group v-model="form.status">
            <el-radio :value="STATUS.enabled">启用</el-radio>
            <el-radio :value="STATUS.disabled">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注" prop="remark">
          <el-input
            v-model="form.remark"
            type="textarea"
            :rows="3"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>
