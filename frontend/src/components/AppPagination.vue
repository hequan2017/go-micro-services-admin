<script setup lang="ts">
// 用 v-model:page、v-model:pageSize 和父组件绑定，父组件监听这两个值的变化去重新查询
defineProps<{
  total: number
}>()

const page = defineModel<number>('page', { default: 1 })
const pageSize = defineModel<number>('pageSize', { default: 10 })
</script>

<template>
  <el-pagination
    v-model:current-page="page"
    v-model:page-size="pageSize"
    :total="total"
    :page-sizes="[10, 20, 50, 100]"
    background
    layout="total, sizes, prev, pager, next, jumper"
    class="pagination"
  />
</template>
