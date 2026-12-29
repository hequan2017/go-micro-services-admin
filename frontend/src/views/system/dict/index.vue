<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { Plus, Refresh, Search } from '@element-plus/icons-vue'
import type { FormInstance, FormRules, TableInstance } from 'element-plus'

import {
  createDictItem,
  createDictType,
  deleteDictItem,
  deleteDictType,
  listDictItems,
  listDictTypes,
  updateDictItem,
  updateDictType,
} from '@/api/dict'
import { PERM } from '@/constants/perm'
import { useList } from '@/composables/useList'
import { useDictStore } from '@/stores/dict'
import { useUserStore } from '@/stores/user'
import {
  STATUS,
  TAG_TYPE_LABEL,
  TAG_TYPES,
  type DictItem,
  type DictItemCreateReq,
  type DictItemUpdateReq,
  type DictType,
  type DictTypeCreateReq,
  type DictTypeListReq,
  type DictTypeUpdateReq,
  type TagType,
} from '@/types'
import { confirmDelete, runAction } from '@/utils/feedback'

const userStore = useUserStore()
// 改了字典之后要丢掉其它页面用的缓存
const dictStore = useDictStore()

// 一点修改权限都没有时（比如只读账号），"操作"这一列整个不显示
const canEdit = computed(() => userStore.hasPerm(PERM.dict.update))
const canDelete = computed(() => userStore.hasPerm(PERM.dict.delete))
const showActions = computed(() => canEdit.value || canDelete.value)

// ---- 左边：字典类型 ----

const {
  list: types,
  total,
  loading,
  page,
  pageSize,
  filters,
  load,
  search,
  resetFilters,
} = useList<DictType, DictTypeListReq>(listDictTypes, { keyword: '' })

const typeTableRef = ref<TableInstance>()
/** 右边正在展示的字典 */
const current = ref<DictType | null>(null)

// 点选另一行，或者下面的 setCurrentRow 之后触发
function onCurrentChange(row: DictType | null) {
  // "取消选中"只会发生在列表重新加载的时候，这时选哪一行由下面的 watch(types) 决定
  if (!row) return
  // 列表重新加载之后行对象是新的。还是同一个字典就不用再取一遍字典项
  if (row.id === current.value?.id) {
    current.value = row
    return
  }
  current.value = row
  void loadItems()
}

// 列表加载完之后右边总要有一个字典：原来选中的还在就沿用，不在（翻页、筛选、删掉了）就选第一个
watch(types, async (rows) => {
  await nextTick()
  if (rows.length === 0) {
    if (current.value) {
      current.value = null
      void loadItems()
    }
    return
  }
  typeTableRef.value?.setCurrentRow(rows.find((row) => row.id === current.value?.id) ?? rows[0])
})

async function handleDeleteType(row: DictType) {
  // 后端也会拦，这里先提示一下，省得等一个注定失败的请求
  if (row.itemCount > 0) {
    ElMessage.warning(`「${row.name}」下还有 ${row.itemCount} 个字典项，请先删除它们`)
    return
  }
  const ok = await confirmDelete(
    `确定要删除字典「${row.name}」吗？用到它的地方会改成显示原始的值。`,
  )
  if (!ok) return
  if (!(await runAction(() => deleteDictType(row.id), '删除成功'))) return

  dictStore.refresh([row.code])
  if (current.value?.id === row.id) current.value = null
  load()
}

// ---- 右边：字典项 ----

const items = ref<DictItem[]>([])
const itemsLoading = ref(false)
// 快速切换字典时，先发的响应回来得晚，不能让它盖掉后发的结果
let itemSeq = 0

async function loadItems() {
  const code = current.value?.code
  const seq = ++itemSeq
  items.value = []
  if (!code) return

  itemsLoading.value = true
  try {
    const data = await listDictItems(code)
    if (seq === itemSeq) {
      items.value = data.list
      // 左边的字典项数量直接跟着改，不用为了它再取一遍字典列表
      if (current.value) current.value.itemCount = data.list.length
    }
  } catch {
    // 错误提示已经给出
  } finally {
    if (seq === itemSeq) itemsLoading.value = false
  }
}

async function handleDeleteItem(row: DictItem) {
  if (!(await confirmDelete(`确定要删除字典项「${row.label}」吗？`))) return
  if (!(await runAction(() => deleteDictItem(row.id), '删除成功'))) return

  dictStore.refresh([row.typeCode])
  await loadItems()
}

// ---- 字典的表单 ----

interface TypeForm {
  id: number
  name: string
  code: string
  status: number
  remark: string
}

function emptyTypeForm(): TypeForm {
  return { id: 0, name: '', code: '', status: STATUS.enabled, remark: '' }
}

const typeFormRef = ref<FormInstance>()
const typeSaving = ref(false)
const typeDialogVisible = ref(false)
const typeForm = reactive<TypeForm>(emptyTypeForm())
const typeIsEdit = computed(() => typeForm.id !== 0)

// 校验规则和后端 rpc/system/internal/logic/system/validate.go 保持一致
const typeRules: FormRules<TypeForm> = {
  name: [
    { required: true, message: '请输入字典名称', trigger: 'blur' },
    { max: 64, message: '不能超过 64 个字符', trigger: 'blur' },
  ],
  code: [
    { required: true, message: '请输入字典编码', trigger: 'blur' },
    {
      pattern: /^[a-z][a-z0-9_]{1,63}$/,
      message: '小写字母开头，2 到 64 位，只能包含小写字母、数字、下划线',
      trigger: 'blur',
    },
  ],
}

function openTypeCreate() {
  Object.assign(typeForm, emptyTypeForm())
  typeDialogVisible.value = true
}

function openTypeEdit(row: DictType) {
  Object.assign(typeForm, emptyTypeForm(), {
    id: row.id,
    name: row.name,
    code: row.code,
    status: row.status,
    remark: row.remark,
  })
  typeDialogVisible.value = true
}

async function handleTypeSubmit() {
  const valid = await typeFormRef.value?.validate().catch(() => false)
  if (!valid) return

  const { id, name, status, remark } = typeForm
  const action = typeIsEdit.value
    ? () => updateDictType({ id, name, status, remark } satisfies DictTypeUpdateReq)
    : () =>
        createDictType({ code: typeForm.code, name, status, remark } satisfies DictTypeCreateReq)

  typeSaving.value = true
  const ok = await runAction(action, typeIsEdit.value ? '修改成功' : '新增成功')
  typeSaving.value = false
  if (!ok) return

  typeDialogVisible.value = false
  dictStore.refresh([typeForm.code])
  load()
}

// ---- 字典项的表单 ----

interface ItemForm {
  id: number
  label: string
  value: string
  tagType: string
  sort: number
  status: number
  remark: string
}

function emptyItemForm(): ItemForm {
  return { id: 0, label: '', value: '', tagType: '', sort: 0, status: STATUS.enabled, remark: '' }
}

const itemFormRef = ref<FormInstance>()
const itemSaving = ref(false)
const itemDialogVisible = ref(false)
const itemForm = reactive<ItemForm>(emptyItemForm())
const itemIsEdit = computed(() => itemForm.id !== 0)
const itemDialogTitle = computed(
  () => `${itemIsEdit.value ? '修改' : '新增'}字典项 - ${current.value?.name ?? ''}`,
)

const itemRules: FormRules<ItemForm> = {
  label: [
    { required: true, message: '请输入显示名称', trigger: 'blur' },
    { max: 64, message: '不能超过 64 个字符', trigger: 'blur' },
  ],
  value: [
    { required: true, message: '请输入键值', trigger: 'blur' },
    {
      pattern: /^[A-Za-z0-9_\-.:]{1,64}$/,
      message: '只能是 1 到 64 位的字母、数字、下划线、短横线、点或冒号，不能有空格',
      trigger: 'blur',
    },
  ],
}

function openItemCreate() {
  Object.assign(itemForm, emptyItemForm())
  itemDialogVisible.value = true
}

function openItemEdit(row: DictItem) {
  Object.assign(itemForm, emptyItemForm(), {
    id: row.id,
    label: row.label,
    value: row.value,
    tagType: row.tagType,
    sort: row.sort,
    status: row.status,
    remark: row.remark,
  })
  itemDialogVisible.value = true
}

async function handleItemSubmit() {
  const typeCode = current.value?.code
  if (!typeCode) return
  const valid = await itemFormRef.value?.validate().catch(() => false)
  if (!valid) return

  const { id, label, value, tagType, sort, status, remark } = itemForm
  const payload = { label, value, tagType, sort, status, remark }
  const action = itemIsEdit.value
    ? () => updateDictItem({ id, ...payload } satisfies DictItemUpdateReq)
    : () => createDictItem({ typeCode, ...payload } satisfies DictItemCreateReq)

  itemSaving.value = true
  const ok = await runAction(action, itemIsEdit.value ? '修改成功' : '新增成功')
  itemSaving.value = false
  if (!ok) return

  itemDialogVisible.value = false
  dictStore.refresh([typeCode])
  await loadItems()
}
</script>

<template>
  <el-card shadow="never">
    <el-row :gutter="16">
      <el-col :xs="24" :sm="10" :md="9" :lg="8">
        <div class="table-toolbar">
          <span class="panel-title">字典类型</span>
          <el-button v-perm="PERM.dict.create" type="primary" :icon="Plus" @click="openTypeCreate">
            新增
          </el-button>
        </div>

        <el-form class="search-form" inline :model="filters" @submit.prevent="search">
          <el-form-item>
            <el-input
              v-model="filters.keyword"
              placeholder="名称 / 编码"
              clearable
              style="width: 140px"
            />
          </el-form-item>
          <el-form-item>
            <el-select
              v-model="filters.status"
              placeholder="全部状态"
              clearable
              style="width: 100px"
            >
              <el-option label="启用" :value="STATUS.enabled" />
              <el-option label="禁用" :value="STATUS.disabled" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :icon="Search" native-type="submit">查询</el-button>
            <el-button @click="resetFilters">重置</el-button>
          </el-form-item>
        </el-form>

        <el-table
          ref="typeTableRef"
          v-loading="loading"
          :data="types"
          row-key="id"
          highlight-current-row
          @current-change="onCurrentChange"
        >
          <el-table-column label="字典" min-width="150">
            <template #default="{ row }">
              <div class="dict-name">{{ row.name }}</div>
              <div class="dict-code">{{ row.code }}</div>
            </template>
          </el-table-column>
          <el-table-column label="字典项" width="76" align="center">
            <template #default="{ row }">{{ row.itemCount }}</template>
          </el-table-column>
          <el-table-column label="状态" width="76" align="center">
            <template #default="{ row }">
              <StatusTag :status="row.status" />
            </template>
          </el-table-column>
          <el-table-column v-if="showActions" label="操作" width="110" fixed="right">
            <template #default="{ row }">
              <div class="table-actions">
                <el-button
                  v-perm="PERM.dict.update"
                  link
                  type="primary"
                  @click="openTypeEdit(row as DictType)"
                >
                  修改
                </el-button>
                <el-button
                  v-perm="PERM.dict.delete"
                  link
                  type="danger"
                  @click="handleDeleteType(row as DictType)"
                >
                  删除
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>

        <AppPagination
          v-model:page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[10, 20, 50]"
          layout="total, prev, pager, next"
        />
      </el-col>

      <el-col :xs="24" :sm="14" :md="15" :lg="16" class="items-col">
        <div class="table-toolbar">
          <span>
            <span class="panel-title">字典项</span>
            <span v-if="current" class="panel-sub">{{ current.name }}（{{ current.code }}）</span>
          </span>
          <div>
            <el-button :icon="Refresh" :disabled="!current" @click="loadItems">刷新</el-button>
            <el-button
              v-perm="PERM.dict.create"
              type="primary"
              :icon="Plus"
              :disabled="!current"
              @click="openItemCreate"
            >
              新增
            </el-button>
          </div>
        </div>

        <el-table v-if="current" v-loading="itemsLoading" :data="items" row-key="id">
          <el-table-column label="显示效果" min-width="120">
            <template #default="{ row }">
              <el-tag v-if="row.tagType" :type="row.tagType as TagType" size="small">
                {{ row.label }}
              </el-tag>
              <span v-else>{{ row.label }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="value" label="键值" min-width="100" />
          <el-table-column prop="sort" label="排序" width="70" align="center" />
          <el-table-column label="状态" width="76" align="center">
            <template #default="{ row }">
              <StatusTag :status="row.status" />
            </template>
          </el-table-column>
          <el-table-column prop="remark" label="备注" min-width="110" show-overflow-tooltip />
          <el-table-column v-if="showActions" label="操作" width="110" fixed="right">
            <template #default="{ row }">
              <div class="table-actions">
                <el-button
                  v-perm="PERM.dict.update"
                  link
                  type="primary"
                  @click="openItemEdit(row as DictItem)"
                >
                  修改
                </el-button>
                <el-button
                  v-perm="PERM.dict.delete"
                  link
                  type="danger"
                  @click="handleDeleteItem(row as DictItem)"
                >
                  删除
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
        <el-empty v-else :image-size="80" description="在左边选择一个字典，这里显示它的字典项" />
      </el-col>
    </el-row>

    <el-dialog
      v-model="typeDialogVisible"
      :title="typeIsEdit ? '修改字典' : '新增字典'"
      width="480px"
      destroy-on-close
    >
      <el-form ref="typeFormRef" :model="typeForm" :rules="typeRules" label-width="80px">
        <el-form-item label="字典名称" prop="name">
          <el-input v-model="typeForm.name" maxlength="64" placeholder="例如 用户状态" />
        </el-form-item>
        <el-form-item label="字典编码" prop="code">
          <!-- 页面靠编码取字典数据，所以创建之后不能改，修改时置灰 -->
          <el-input
            v-model="typeForm.code"
            :disabled="typeIsEdit"
            maxlength="64"
            placeholder="小写字母开头，例如 sys_user_status"
          />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="typeForm.status">
            <el-radio :value="STATUS.enabled">启用</el-radio>
            <el-radio :value="STATUS.disabled">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注" prop="remark">
          <el-input
            v-model="typeForm.remark"
            type="textarea"
            :rows="2"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="typeDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="typeSaving" @click="handleTypeSubmit">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="itemDialogVisible" :title="itemDialogTitle" width="480px" destroy-on-close>
      <el-form ref="itemFormRef" :model="itemForm" :rules="itemRules" label-width="80px">
        <el-form-item label="显示名称" prop="label">
          <el-input v-model="itemForm.label" maxlength="64" placeholder="例如 启用" />
        </el-form-item>
        <el-form-item label="键值" prop="value">
          <el-input
            v-model="itemForm.value"
            maxlength="64"
            placeholder="数据里实际存的值，例如 1"
          />
        </el-form-item>
        <el-form-item label="显示样式" prop="tagType">
          <el-select v-model="itemForm.tagType">
            <el-option
              v-for="tagType in TAG_TYPES"
              :key="tagType"
              :label="TAG_TYPE_LABEL[tagType]"
              :value="tagType"
            >
              <span class="tag-option">
                <el-tag v-if="tagType" :type="tagType" size="small">文字</el-tag>
                <span v-else>文字</span>
                <span>{{ TAG_TYPE_LABEL[tagType] }}</span>
              </span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="显示效果">
          <el-tag v-if="itemForm.tagType" :type="itemForm.tagType as TagType" size="small">
            {{ itemForm.label || '预览' }}
          </el-tag>
          <span v-else>{{ itemForm.label || '预览' }}</span>
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input-number v-model="itemForm.sort" :min="0" :max="9999" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="itemForm.status">
            <el-radio :value="STATUS.enabled">启用</el-radio>
            <el-radio :value="STATUS.disabled">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注" prop="remark">
          <el-input
            v-model="itemForm.remark"
            type="textarea"
            :rows="2"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="itemDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="itemSaving" @click="handleItemSubmit">确定</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<style scoped>
.panel-title {
  font-size: 15px;
  font-weight: 600;
}

.panel-sub {
  margin-left: 8px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.dict-name {
  font-weight: 500;
}

/* 编码是给程序用的，弱化显示，等宽字体方便对照 */
.dict-code {
  font-size: 12px;
  font-family: var(--el-font-family-mono, monospace);
  color: var(--el-text-color-secondary);
}

.tag-option {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* 窄屏时两栏上下排列，中间留出间距 */
@media (width <= 767px) {
  .items-col {
    margin-top: 16px;
  }
}
</style>
