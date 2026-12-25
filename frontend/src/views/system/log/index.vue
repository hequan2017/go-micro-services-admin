<script setup lang="ts">
import { Delete, Refresh, Search } from '@element-plus/icons-vue'
import { computed } from 'vue'

import { clearLogs, listLogs } from '@/api/log'
import { PERM } from '@/constants/perm'
import { useDictOptions } from '@/composables/useDict'
import { useList } from '@/composables/useList'
import { DICT_CODE, LOG_RESULT, MODULE_LABEL } from '@/types'
import type { OperationLog } from '@/types'
import { formatDateTime } from '@/utils/format'
import { runAction } from '@/utils/feedback'

defineOptions({ name: 'SystemLogPage' })

// 页面上的筛选条件。时间范围交给后端时换算成秒级时间戳
interface LogFilters {
  keyword: string
  module: string
  /** 1 只看成功的，2 只看失败的 */
  result?: number
  /** 选中的时间范围 [开始, 结束]，毫秒时间戳。清空之后 Element Plus 给的是 null，不是空数组 */
  range?: number[] | null
}

const { list, total, loading, page, pageSize, filters, load, search, resetFilters } = useList<
  OperationLog,
  LogFilters
>(
  ({ range, ...params }) => {
    // range 可能是 null（清空了时间范围），直接解构会抛错，列表就再也不刷新了
    const [start, end] = range ?? []
    return listLogs({
      ...params,
      startTime: start ? Math.floor(Number(start) / 1000) : undefined,
      endTime: end ? Math.floor(Number(end) / 1000) : undefined,
    })
  },
  { keyword: '', module: '', range: [] },
)

const moduleOptions = computed(() =>
  Object.entries(MODULE_LABEL).map(([value, label]) => ({ value, label })),
)
const moduleLabel = (code: string) => MODULE_LABEL[code] ?? code

// 结果的名称取字典，管理员在字典管理里改了这里跟着变；字典里没有时用写死的"成功 / 失败"
const RESULT_FALLBACK = [
  { label: '成功', value: String(LOG_RESULT.success), tagType: 'success' },
  { label: '失败', value: String(LOG_RESULT.failed), tagType: 'danger' },
]
const resultOptions = useDictOptions(DICT_CODE.operationResult, [
  { label: '成功', value: LOG_RESULT.success },
  { label: '失败', value: LOG_RESULT.failed },
])

const methodTagType = (method: string) => {
  if (method === 'POST') return 'primary'
  if (method === 'DELETE') return 'danger'
  return 'warning'
}

/** 请求参数是 JSON 文本，排版之后再显示；不是 JSON 就原样显示 */
function prettyParams(params: string) {
  if (!params) return '-'
  try {
    return JSON.stringify(JSON.parse(params), null, 2)
  } catch {
    return params
  }
}

async function handleClear() {
  let days: string
  try {
    const result = await ElMessageBox.prompt(
      '删除多少天之前的操作日志？删除后不可恢复。',
      '清理操作日志',
      {
        type: 'warning',
        confirmButtonText: '清理',
        confirmButtonClass: 'el-button--danger',
        cancelButtonText: '取消',
        inputValue: '30',
        inputPattern: /^[1-9]\d{0,3}$/,
        inputErrorMessage: '请输入 1 到 9999 之间的天数',
      },
    )
    days = result.value
  } catch {
    return
  }
  const before = Math.floor(Date.now() / 1000) - Number(days) * 24 * 60 * 60
  if (!(await runAction(() => clearLogs(before), '清理完成'))) return
  // 当前页的日志可能都被删掉了，useList 会翻回最后一个有数据的页
  void load()
}
</script>

<template>
  <div>
    <el-form inline :model="filters" @submit.prevent="search">
      <el-form-item label="用户">
        <el-input v-model="filters.keyword" placeholder="用户名" clearable style="width: 160px" />
      </el-form-item>
      <el-form-item label="模块">
        <el-select v-model="filters.module" placeholder="全部" clearable style="width: 130px">
          <el-option
            v-for="item in moduleOptions"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="结果">
        <el-select v-model="filters.result" placeholder="全部" clearable style="width: 120px">
          <el-option
            v-for="item in resultOptions"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="时间">
        <el-date-picker
          v-model="filters.range"
          type="datetimerange"
          value-format="x"
          range-separator="到"
          start-placeholder="开始时间"
          end-placeholder="结束时间"
          style="width: 360px"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" native-type="submit">查询</el-button>
        <el-button :icon="Refresh" @click="resetFilters">重置</el-button>
      </el-form-item>
    </el-form>

    <div class="table-toolbar">
      <span>共 {{ total }} 条</span>
      <el-button v-perm="PERM.log.clear" type="danger" plain :icon="Delete" @click="handleClear">
        清理日志
      </el-button>
    </div>

    <el-table v-loading="loading" :data="list" row-key="id">
      <el-table-column type="expand">
        <template #default="{ row }">
          <div class="log-detail">
            <div class="log-detail-row">
              <span class="log-detail-label">请求参数</span>
              <pre class="log-params">{{ prettyParams(row.params) }}</pre>
            </div>
            <div v-if="row.code !== 0" class="log-detail-row">
              <span class="log-detail-label">失败原因</span>
              <span>
                HTTP {{ row.statusCode }}，业务码 {{ row.code }}：{{ row.message || '-' }}
              </span>
            </div>
            <div class="log-detail-row">
              <span class="log-detail-label">User Agent</span>
              <span class="log-detail-value">{{ row.userAgent || '-' }}</span>
            </div>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="时间" width="170">
        <template #default="{ row }">{{ formatDateTime(row.createdAt) }}</template>
      </el-table-column>
      <el-table-column label="用户" min-width="130">
        <template #default="{ row }">
          {{ row.username || '-' }}
          <span v-if="row.userId" class="log-user-id">#{{ row.userId }}</span>
        </template>
      </el-table-column>
      <el-table-column label="模块" width="100">
        <template #default="{ row }">{{ moduleLabel(row.module) }}</template>
      </el-table-column>
      <el-table-column label="操作" prop="name" min-width="130" />
      <el-table-column label="请求" min-width="230">
        <template #default="{ row }">
          <el-tag size="small" class="log-method" :type="methodTagType(row.method)">
            {{ row.method }}
          </el-tag>
          <span class="log-path">{{ row.path }}</span>
        </template>
      </el-table-column>
      <el-table-column label="结果" width="90" align="center">
        <template #default="{ row }">
          <el-tooltip v-if="row.code !== 0" :content="row.message || '请求失败'" placement="top">
            <DictTag
              :code="DICT_CODE.operationResult"
              :value="LOG_RESULT.failed"
              :fallback="RESULT_FALLBACK"
            />
          </el-tooltip>
          <DictTag
            v-else
            :code="DICT_CODE.operationResult"
            :value="LOG_RESULT.success"
            :fallback="RESULT_FALLBACK"
          />
        </template>
      </el-table-column>
      <el-table-column label="耗时" width="90" align="right">
        <template #default="{ row }">{{ row.durationMs }} ms</template>
      </el-table-column>
      <el-table-column label="IP" prop="clientIp" width="140" show-overflow-tooltip />
    </el-table>

    <AppPagination v-model:page="page" v-model:page-size="pageSize" :total="total" />
  </div>
</template>

<style scoped>
.log-detail {
  padding: 4px 16px 4px 56px;
}

.log-detail-row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.log-detail-row + .log-detail-row {
  margin-top: 8px;
}

.log-detail-label {
  flex-shrink: 0;
  width: 70px;
  color: var(--el-text-color-secondary);
}

.log-params {
  flex: 1;
  margin: 0;
  padding: 8px 12px;
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
  background-color: var(--el-fill-color-light);
  border-radius: 4px;
}

.log-detail-value {
  word-break: break-all;
}

.log-user-id {
  margin-left: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.log-method {
  width: 64px;
  justify-content: center;
}

.log-path {
  margin-left: 8px;
}
</style>
