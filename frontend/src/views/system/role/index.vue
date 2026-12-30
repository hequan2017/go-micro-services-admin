<script setup lang="ts">
import { computed, nextTick, reactive, ref } from 'vue'
import { Plus, Refresh, Search } from '@element-plus/icons-vue'
import type { ElTree, FormInstance, FormRules } from 'element-plus'

import { getMenuTree } from '@/api/menu'
import { createRole, deleteRole, getRole, listRoles, setRoleMenus, updateRole } from '@/api/role'
import { PERM } from '@/constants/perm'
import { useList } from '@/composables/useList'
import { useUserStore } from '@/stores/user'
import { MENU_TYPE, STATUS, SUPER_ADMIN_ROLE } from '@/types'
import type { Menu, Role, RoleCreateReq, RoleListReq, RoleUpdateReq } from '@/types'
import { formatDateTime } from '@/utils/format'
import { confirmDelete, runAction } from '@/utils/feedback'
import { collectMenuIds, normalizeMenuTree } from '@/utils/menu'

const userStore = useUserStore()

const { list, total, loading, page, pageSize, filters, load, search, resetFilters } = useList<
  Role,
  RoleListReq
>(listRoles, { keyword: '' })

// 一点操作权限都没有时（比如只读账号），"操作"这一列整个不显示
const showActions = computed(() => userStore.hasPerm([PERM.role.update, PERM.role.delete]))

async function handleDelete(row: Role) {
  if (
    !(await confirmDelete(`确定要删除角色「${row.name}」吗？已经分配给它的用户会失去这个角色。`))
  ) {
    return
  }
  if (await runAction(() => deleteRole(row.id), '删除成功')) load()
}

// ---- 新增 / 修改 ----

interface RoleForm {
  id: number
  name: string
  code: string
  status: number
  sort: number
  remark: string
}

function emptyForm(): RoleForm {
  return { id: 0, name: '', code: '', status: STATUS.enabled, sort: 0, remark: '' }
}

const formRef = ref<FormInstance>()
const saving = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const dialogTitle = computed(() => (isEdit.value ? '修改角色' : '新增角色'))
const form = reactive<RoleForm>(emptyForm())

// 校验规则和后端 rpc/system/internal/logic/system/validate.go 保持一致
const rules: FormRules<RoleForm> = {
  name: [
    { required: true, message: '请输入角色名称', trigger: 'blur' },
    { max: 64, message: '不能超过 64 个字符', trigger: 'blur' },
  ],
  code: [
    { required: true, message: '请输入角色编码', trigger: 'blur' },
    {
      pattern: /^[a-z][a-z0-9_]{1,31}$/,
      message: '小写字母开头，2 到 32 位，只能包含小写字母、数字、下划线',
      trigger: 'blur',
    },
  ],
}

function openCreate() {
  isEdit.value = false
  Object.assign(form, emptyForm())
  dialogVisible.value = true
}

function openEdit(row: Role) {
  isEdit.value = true
  Object.assign(form, emptyForm(), {
    id: row.id,
    name: row.name,
    code: row.code,
    status: row.status,
    sort: row.sort,
    remark: row.remark,
  })
  dialogVisible.value = true
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  const payload = {
    name: form.name,
    code: form.code,
    status: form.status,
    sort: form.sort,
    remark: form.remark,
  }
  const action = isEdit.value
    ? () => updateRole({ id: form.id, ...payload } satisfies RoleUpdateReq)
    : () => createRole(payload satisfies RoleCreateReq)

  saving.value = true
  const ok = await runAction(action, isEdit.value ? '修改成功' : '新增成功')
  saving.value = false
  if (!ok) return
  dialogVisible.value = false
  load()
}

// ---- 分配权限 ----

const permDialog = reactive({ visible: false, roleId: 0, roleName: '', saving: false })
const permTreeRef = ref<InstanceType<typeof ElTree>>()
const menuLoading = ref(false)
const menuTree = ref<Menu[]>([])

// 每次打开递增的序号。关掉弹窗之后很快又打开了另一个角色的，前一个角色的响应回来得再晚也不采用：
// 弹窗和树是共用的，否则它会把那个角色勾选的菜单套到当前的树上，一保存就写错了权限
let permSeq = 0

async function openPermission(row: Role) {
  const current = ++permSeq
  permDialog.roleId = row.id
  permDialog.roleName = row.name
  permDialog.visible = true
  menuLoading.value = true
  try {
    // 菜单树（含按钮）和这个角色已经勾选的菜单 ID 一起拿
    const [tree, detail] = await Promise.all([getMenuTree(), getRole(row.id)])
    if (current !== permSeq) return
    menuTree.value = normalizeMenuTree(tree.list)
    // 树渲染出来之后才能勾选
    await nextTick()
    if (current !== permSeq) return
    permTreeRef.value?.setCheckedKeys(detail.menuIds)
  } catch {
    // 错误提示已经给出，弹窗里是空的
  } finally {
    // 已经被更新的打开操作取代时不动 loading，让它跟着最新的那次走
    if (current === permSeq) menuLoading.value = false
  }
}

function checkAll(checked: boolean) {
  permTreeRef.value?.setCheckedKeys(checked ? collectMenuIds(menuTree.value) : [])
}

async function handlePermissionSubmit() {
  // 开了 check-strictly，勾选的就是最终结果，不含"半选"的父节点
  const menuIds = (permTreeRef.value?.getCheckedKeys() ?? []) as number[]
  permDialog.saving = true
  const ok = await runAction(() => setRoleMenus(permDialog.roleId, menuIds), '权限已保存')
  permDialog.saving = false
  if (ok) permDialog.visible = false
}
</script>

<template>
  <el-card shadow="never">
    <el-form class="search-form" inline :model="filters" @submit.prevent="search">
      <el-form-item label="关键词">
        <el-input
          v-model="filters.keyword"
          placeholder="角色名称 / 编码"
          clearable
          style="width: 200px"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" native-type="submit">查询</el-button>
        <el-button :icon="Refresh" @click="resetFilters">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="table-toolbar">
      <span>共 {{ total }} 个角色</span>
      <el-button v-perm="PERM.role.create" type="primary" :icon="Plus" @click="openCreate">
        新增角色
      </el-button>
    </div>

    <el-table v-loading="loading" :data="list" row-key="id">
      <el-table-column prop="name" label="角色名称" min-width="160">
        <template #default="{ row }">
          <span>{{ row.name }}</span>
          <el-tag
            v-if="row.code === SUPER_ADMIN_ROLE"
            size="small"
            type="warning"
            class="builtin-tag"
          >
            内置
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="code" label="角色编码" min-width="140" />
      <el-table-column label="状态" width="90" align="center">
        <template #default="{ row }">
          <StatusTag :status="row.status" />
        </template>
      </el-table-column>
      <el-table-column prop="sort" label="排序" width="80" align="center" />
      <el-table-column prop="remark" label="备注" min-width="160" show-overflow-tooltip />
      <el-table-column label="创建时间" width="170">
        <template #default="{ row }">{{ formatDateTime(row.createdAt) }}</template>
      </el-table-column>
      <el-table-column v-if="showActions" label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <div class="table-actions">
            <el-button
              v-perm="PERM.role.update"
              link
              type="primary"
              @click="openPermission(row as Role)"
            >
              分配权限
            </el-button>
            <el-button v-perm="PERM.role.update" link type="primary" @click="openEdit(row as Role)">
              修改
            </el-button>
            <el-button
              v-if="row.code !== SUPER_ADMIN_ROLE"
              v-perm="PERM.role.delete"
              link
              type="danger"
              @click="handleDelete(row as Role)"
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
        <el-form-item label="角色名称" prop="name">
          <el-input v-model="form.name" maxlength="64" />
        </el-form-item>
        <el-form-item label="角色编码" prop="code">
          <!-- 编码创建后不建议修改，所以修改时置灰 -->
          <el-input
            v-model="form.code"
            :disabled="isEdit"
            maxlength="32"
            placeholder="小写字母开头，例如 editor"
          />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="form.status">
            <el-radio :value="STATUS.enabled">启用</el-radio>
            <el-radio :value="STATUS.disabled">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input-number v-model="form.sort" :min="0" :max="9999" />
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

    <el-dialog
      v-model="permDialog.visible"
      :title="`分配权限 - ${permDialog.roleName}`"
      width="560px"
      destroy-on-close
    >
      <div class="perm-toolbar">
        <span class="perm-tip">勾选这个角色可以看到的菜单和可以用的按钮</span>
        <div>
          <el-button link type="primary" @click="checkAll(true)">全选</el-button>
          <el-button link type="primary" @click="checkAll(false)">清空</el-button>
        </div>
      </div>
      <!-- 父子节点各勾各的：角色可以只拥有某个页面，而不拥有同级其它页面 -->
      <el-tree
        ref="permTreeRef"
        v-loading="menuLoading"
        :data="menuTree"
        node-key="id"
        show-checkbox
        check-strictly
        default-expand-all
        :props="{ label: 'name' }"
      >
        <template #default="{ data }">
          <span class="perm-node">
            <span>{{ data.name }}</span>
            <!-- 按钮没有页面意义，把权限码显示出来方便对照 -->
            <el-tag v-if="data.type === MENU_TYPE.button" size="small" type="info">
              {{ data.permission }}
            </el-tag>
          </span>
        </template>
      </el-tree>
      <template #footer>
        <el-button @click="permDialog.visible = false">取消</el-button>
        <el-button type="primary" :loading="permDialog.saving" @click="handlePermissionSubmit">
          保存
        </el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<style scoped>
.builtin-tag {
  margin-left: 8px;
}

.perm-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.perm-tip {
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.perm-node {
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
