<script setup lang="ts">
// 用 v-model:page、v-model:pageSize 和父组件绑定，父组件监听这两个值的变化去重新查询
withDefaults(
  defineProps<{
    total: number
    /** el-pagination 的 layout；地方窄的时候可以传精简一点的 */
    layout?: string
    /** 可选的每页条数 */
    pageSizes?: number[]
  }>(),
  { layout: 'total, sizes, prev, pager, next, jumper', pageSizes: () => [10, 20, 50, 100] },
)

const page = defineModel<number>('page', { default: 1 })
const pageSize = defineModel<number>('pageSize', { default: 10 })
</script>

<template>
  <el-pagination
    v-model:current-page="page"
    v-model:page-size="pageSize"
    :total="total"
    :page-sizes="pageSizes"
    :layout="layout"
    background
    class="pagination"
  />
</template>
