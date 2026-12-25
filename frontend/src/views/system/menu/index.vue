<script setup lang="ts">
import * as ElementPlusIcons from '@element-plus/icons-vue'
import { computed, reactive, ref } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'

import { createMenu, deleteMenu, getMenuTree, updateMenu } from '@/api/menu'
import { PERM } from '@/constants/perm'
import { useUserStore } from '@/stores/user'
import { DICT_CODE, MENU_TYPE, STATUS } from '@/types'
import type { Menu, MenuCreateReq, MenuType, MenuUpdateReq } from '@/types'
import { confirmDelete, runAction } from '@/utils/feedback'
import { excludeMenuSubtree, normalizeMenuTree } from '@/utils/menu'

// 图标下拉里列出 Element Plus 的全部图标，选中的名字存到菜单的 icon 字段，侧边栏按名字渲染
const iconNames = Object.keys(ElementPlusIcons).sort()

const typeMeta: Record<MenuType, { label: string; tag: 'primary' | 'success' | 'info' }> = {
  [MENU_TYPE.dir]: { label: '目录', tag: 'primary' },
  [MENU_TYPE.menu]: { label: '菜单', tag: 'success' },
  [MENU_TYPE.button]: { label: '按钮', tag: 'info' },
}

function typeInfo(type: number) {
  return typeMeta[type as MenuType] ?? { label: '未知', tag: 'info' }
}

// 列表里"类型"这一列取菜单类型字典，管理员改了名称或样式这里跟着变；字典里没有时用上面写死的
const TYPE_FALLBACK = Object.values(MENU_TYPE).map((type) => ({
  label: typeMeta[type].label,
  value: String(type),
  tagType: typeMeta[type].tag,
}))

// ---- 列表（树形表格，不分页） ----

const userStore = useUserStore()

// 一点操作权限都没有时（比如只读账号），"操作"这一列整个不显示
const showActions = computed(() =>
  userStore.hasPerm([PERM.menu.create, PERM.menu.update, PERM.menu.delete]),
)

const loading = ref(false)
const menus = ref<Menu[]>([])

async function loadMenus() {
  loading.value = true
  try {
    const data = await getMenuTree()
    menus.value = normalizeMenuTree(data.list)
  } catch {
    // 错误提示已经给出，表格保持为空
  } finally {
    loading.value = false
  }
}
void loadMenus()

async function handleDelete(row: Menu) {
  const hint = row.children?.length ? '它下面的子菜单会一起删除。' : ''
  if (!(await confirmDelete(`确定要删除${typeInfo(row.type).label}「${row.name}」吗？${hint}`))) {
    return
  }
  if (await runAction(() => deleteMenu(row.id), '删除成功')) loadMenus()
}

// ---- 新增 / 修改 ----

interface MenuForm {
  id: number
  /** 上级菜单；清空（undefined）表示顶级 */
  parentId: number | undefined
  type: MenuType
  name: string
  path: string
  component: string
  permission: string
  icon: string
  sort: number
  status: number
}

function emptyForm(type: MenuType = MENU_TYPE.menu, parentId?: number): MenuForm {
  return {
    id: 0,
    parentId,
    type,
    name: '',
    path: '',
    component: '',
    permission: '',
    icon: '',
    sort: 0,
    status: STATUS.enabled,
  }
}

const formRef = ref<FormInstance>()
const saving = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const dialogTitle = computed(() => (isEdit.value ? '修改菜单' : '新增菜单'))
const form = reactive<MenuForm>(emptyForm())

// "上级菜单"只能选目录或菜单；编辑时还要去掉自己这一支，不然会把自己挂到自己下面
const parentOptions = computed(() => {
  const keepNavigable = (list: Menu[]): Menu[] =>
    list
      .filter((menu) => menu.type !== MENU_TYPE.button)
      .map((menu) => ({ ...menu, children: keepNavigable(menu.children ?? []) }))
  const tree = keepNavigable(menus.value)
  return form.id ? excludeMenuSubtree(tree, form.id) : tree
})

// 校验规则和后端 rpc/system/internal/logic/system/validate.go 保持一致；哪些字段必填取决于菜单类型
const isButton = computed(() => form.type === MENU_TYPE.button)
const isMenu = computed(() => form.type === MENU_TYPE.menu)
const rules = computed<FormRules<MenuForm>>(() => ({
  name: [
    { required: true, message: '请输入名称', trigger: 'blur' },
    { max: 64, message: '不能超过 64 个字符', trigger: 'blur' },
  ],
  path: [
    { required: !isButton.value, message: '请输入路由地址', trigger: 'blur' },
    {
      pattern: /^[a-zA-Z0-9_\-/]+$/,
      message: '只能包含字母、数字、下划线、中划线和 /',
      trigger: 'blur',
    },
  ],
  component: [{ required: isMenu.value, message: '请输入组件路径', trigger: 'blur' }],
  permission: [
    { required: isButton.value, message: '按钮必须填写权限码', trigger: 'blur' },
    {
      pattern: /^[a-z][a-z0-9_]*(?::[a-z][a-z0-9_]*)+$/,
      message: '格式形如 system:user:create，只能用小写字母、数字和下划线',
      trigger: 'blur',
    },
  ],
}))

/** 目录下面默认新建菜单，菜单下面默认新建按钮 */
function childType(parent: Menu): MenuType {
  return parent.type === MENU_TYPE.dir ? MENU_TYPE.menu : MENU_TYPE.button
}

function openCreate(parent?: Menu) {
  isEdit.value = false
  Object.assign(form, emptyForm(parent ? childType(parent) : MENU_TYPE.menu, parent?.id))
  dialogVisible.value = true
}

function openEdit(row: Menu) {
  isEdit.value = true
  Object.assign(form, emptyForm(), {
    id: row.id,
    parentId: row.parentId || undefined,
    type: row.type,
    name: row.name,
    path: row.path,
    component: row.component,
    permission: row.permission,
    icon: row.icon,
    sort: row.sort,
    status: row.status,
  })
  dialogVisible.value = true
}

/** 换类型后必填项变了，去掉旧的校验提示 */
function handleTypeChange() {
  formRef.value?.clearValidate()
}

function buildPayload(): MenuCreateReq {
  return {
    // 清空上级菜单时是 undefined，统一成 0
    parentId: Number(form.parentId) || 0,
    type: form.type,
    name: form.name,
    // 只提交当前类型用得上的字段
    path: isButton.value ? '' : form.path,
    component: isMenu.value ? form.component : '',
    permission: isButton.value || isMenu.value ? form.permission : '',
    icon: isButton.value ? '' : form.icon,
    sort: form.sort,
    status: form.status,
  }
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  const payload = buildPayload()
  const action = isEdit.value
    ? () => updateMenu({ id: form.id, ...payload } satisfies MenuUpdateReq)
    : () => createMenu(payload)

  saving.value = true
  const ok = await runAction(action, isEdit.value ? '修改成功' : '新增成功')
  saving.value = false
  if (!ok) return
  dialogVisible.value = false
  // 改动会影响到当前用户的侧边栏，下次打开页面（重新拉取菜单）时生效
  loadMenus()
}
</script>

<template>
  <el-card shadow="never">
    <div class="table-toolbar">
      <span>共 {{ menus.length }} 个顶级菜单。菜单的改动在下一次进入系统时生效</span>
      <el-button v-perm="PERM.menu.create" type="primary" :icon="Plus" @click="openCreate()">
        新增菜单
      </el-button>
    </div>

    <el-table
      v-loading="loading"
      :data="menus"
      row-key="id"
      default-expand-all
      :tree-props="{ children: 'children' }"
    >
      <el-table-column label="名称" min-width="200">
        <template #default="{ row }">
          <AppIcon v-if="row.icon" :name="row.icon" class="menu-icon" />
          <span>{{ row.name }}</span>
        </template>
      </el-table-column>
      <el-table-column label="类型" width="80" align="center">
        <template #default="{ row }">
          <DictTag :code="DICT_CODE.menuType" :value="row.type" :fallback="TYPE_FALLBACK" />
        </template>
      </el-table-column>
      <el-table-column prop="sort" label="排序" width="70" align="center" />
      <el-table-column prop="path" label="路由地址" min-width="130" />
      <el-table-column prop="component" label="组件路径" min-width="160" />
      <el-table-column prop="permission" label="权限码" min-width="170" />
      <el-table-column label="状态" width="80" align="center">
        <template #default="{ row }">
          <StatusTag :status="row.status" />
        </template>
      </el-table-column>
      <el-table-column v-if="showActions" label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <div class="table-actions">
            <!-- 按钮下面不能再挂东西 -->
            <el-button
              v-if="row.type !== MENU_TYPE.button"
              v-perm="PERM.menu.create"
              link
              type="primary"
              @click="openCreate(row as Menu)"
            >
              新增
            </el-button>
            <el-button v-perm="PERM.menu.update" link type="primary" @click="openEdit(row as Menu)">
              修改
            </el-button>
            <el-button
              v-perm="PERM.menu.delete"
              link
              type="danger"
              @click="handleDelete(row as Menu)"
            >
              删除
            </el-button>
          </div>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="600px" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item label="上级菜单" prop="parentId">
          <!-- 菜单数据里显示名称的字段是 name，要显式告诉 tree-select，否则下拉里显示的是菜单 ID -->
          <el-tree-select
            v-model="form.parentId"
            :data="parentOptions"
            :props="{ label: 'name' }"
            node-key="id"
            check-strictly
            default-expand-all
            clearable
            placeholder="不选表示顶级菜单"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="类型" prop="type">
          <el-radio-group v-model="form.type" @change="handleTypeChange">
            <el-radio-button v-for="(meta, type) in typeMeta" :key="type" :value="Number(type)">
              {{ meta.label }}
            </el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="名称" prop="name">
          <el-input v-model="form.name" maxlength="64" />
        </el-form-item>
        <el-form-item v-if="!isButton" label="路由地址" prop="path">
          <el-input
            v-model="form.path"
            :placeholder="form.parentId ? '相对路径，例如 user' : '以 / 开头，例如 /system'"
            maxlength="128"
          />
        </el-form-item>
        <el-form-item v-if="isMenu" label="组件路径" prop="component">
          <el-input
            v-model="form.component"
            placeholder="对应 src/views 下的文件，例如 system/user/index"
            maxlength="128"
          />
        </el-form-item>
        <el-form-item label="权限码" prop="permission">
          <el-input
            v-model="form.permission"
            :placeholder="
              isButton ? '必填，例如 system:user:create' : '可选，例如 system:user:list'
            "
            maxlength="64"
          />
        </el-form-item>
        <el-form-item v-if="!isButton" label="图标" prop="icon">
          <el-select
            v-model="form.icon"
            clearable
            filterable
            placeholder="侧边栏里显示的图标"
            style="width: 100%"
          >
            <el-option v-for="name in iconNames" :key="name" :label="name" :value="name">
              <span class="icon-option">
                <AppIcon :name="name" />
                <span>{{ name }}</span></span
              >
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input-number v-model="form.sort" :min="0" :max="9999" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="form.status">
            <el-radio :value="STATUS.enabled">{{ isButton ? '启用' : '显示' }}</el-radio>
            <el-radio :value="STATUS.disabled">{{ isButton ? '禁用' : '隐藏' }}</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<style scoped>
.menu-icon {
  margin-right: 6px;
  vertical-align: middle;
  color: var(--el-text-color-secondary);
}

.icon-option {
  display: flex;
  align-items: center;
  gap: 10px;
}
</style>
