<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { Plus, Refresh, Search } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'

import { createArticle, deleteArticle, listArticles, updateArticle } from '@/api/article'
import { PERM } from '@/constants/perm'
import { useList } from '@/composables/useList'
import { useUserStore } from '@/stores/user'
import { DICT_CODE, STATUS } from '@/types'
import type { Article, ArticleCreateReq, ArticleListReq, ArticleUpdateReq } from '@/types'
import { formatDateTime } from '@/utils/format'
import { confirmDelete, runAction } from '@/utils/feedback'

// 标题长度上限，和后端 rpc/example/internal/model/article.go 的 MaxTitleLength 一致
const MAX_TITLE_LENGTH = 128

const userStore = useUserStore()

const { list, total, loading, page, pageSize, filters, load, search, resetFilters } = useList<
  Article,
  ArticleListReq
>(listArticles, { keyword: '' })

// 一点操作权限都没有时（比如只读账号），"操作"这一列整个不显示
const showActions = computed(() => userStore.hasPerm([PERM.article.update, PERM.article.delete]))

async function handleDelete(row: Article) {
  if (!(await confirmDelete(`确定要删除文章「${row.title}」吗？删除后不可恢复。`))) return
  if (await runAction(() => deleteArticle(row.id), '删除成功')) load()
}

// ---- 新增 / 修改 ----

interface ArticleForm {
  id: number
  title: string
  content: string
  status: number
}

function emptyForm(): ArticleForm {
  return { id: 0, title: '', content: '', status: STATUS.enabled }
}

const formRef = ref<FormInstance>()
const saving = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const dialogTitle = computed(() => (isEdit.value ? '修改文章' : '新增文章'))
const form = reactive<ArticleForm>(emptyForm())

const rules: FormRules<ArticleForm> = {
  title: [
    { required: true, message: '请输入标题', trigger: 'blur' },
    { max: MAX_TITLE_LENGTH, message: `不能超过 ${MAX_TITLE_LENGTH} 个字符`, trigger: 'blur' },
  ],
}

function openCreate() {
  isEdit.value = false
  Object.assign(form, emptyForm())
  dialogVisible.value = true
}

function openEdit(row: Article) {
  isEdit.value = true
  Object.assign(form, emptyForm(), {
    id: row.id,
    title: row.title,
    content: row.content,
    status: row.status,
  })
  dialogVisible.value = true
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  const payload = { title: form.title, content: form.content, status: form.status }
  const action = isEdit.value
    ? () => updateArticle({ id: form.id, ...payload } satisfies ArticleUpdateReq)
    : () => createArticle(payload satisfies ArticleCreateReq)

  saving.value = true
  const ok = await runAction(action, isEdit.value ? '修改成功' : '新增成功')
  saving.value = false
  if (!ok) return
  dialogVisible.value = false
  load()
}
</script>

<template>
  <el-card shadow="never">
    <el-form class="search-form" inline :model="filters" @submit.prevent="search">
      <el-form-item label="关键词">
        <el-input v-model="filters.keyword" placeholder="标题" clearable style="width: 240px" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" native-type="submit">查询</el-button>
        <el-button :icon="Refresh" @click="resetFilters">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="table-toolbar">
      <span>共 {{ total }} 篇文章</span>
      <el-button v-perm="PERM.article.create" type="primary" :icon="Plus" @click="openCreate">
        新增文章
      </el-button>
    </div>

    <el-table v-loading="loading" :data="list" row-key="id">
      <el-table-column prop="title" label="标题" min-width="240" show-overflow-tooltip />
      <el-table-column label="状态" width="90" align="center">
        <template #default="{ row }">
          <StatusTag
            :status="row.status"
            enabled-text="已发布"
            disabled-text="草稿"
            :dict-code="DICT_CODE.articleStatus"
          />
        </template>
      </el-table-column>
      <el-table-column label="创建时间" width="170">
        <template #default="{ row }">{{ formatDateTime(row.createdAt) }}</template>
      </el-table-column>
      <el-table-column label="更新时间" width="170">
        <template #default="{ row }">{{ formatDateTime(row.updatedAt) }}</template>
      </el-table-column>
      <el-table-column v-if="showActions" label="操作" width="150" fixed="right">
        <template #default="{ row }">
          <div class="table-actions">
            <el-button
              v-perm="PERM.article.update"
              link
              type="primary"
              @click="openEdit(row as Article)"
            >
              修改
            </el-button>
            <el-button
              v-perm="PERM.article.delete"
              link
              type="danger"
              @click="handleDelete(row as Article)"
            >
              删除
            </el-button>
          </div>
        </template>
      </el-table-column>
    </el-table>

    <AppPagination v-model:page="page" v-model:page-size="pageSize" :total="total" />

    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="640px" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="60px">
        <el-form-item label="标题" prop="title">
          <el-input v-model="form.title" :maxlength="MAX_TITLE_LENGTH" show-word-limit />
        </el-form-item>
        <el-form-item label="内容" prop="content">
          <el-input v-model="form.content" type="textarea" :rows="8" placeholder="支持纯文本" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="form.status">
            <el-radio :value="STATUS.enabled">发布</el-radio>
            <el-radio :value="STATUS.disabled">草稿</el-radio>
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
