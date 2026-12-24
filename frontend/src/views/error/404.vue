<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()
</script>

<template>
  <div class="error-page">
    <el-result
      icon="error"
      title="404"
      sub-title="页面不存在，或者已经被移走。可以在侧边栏里找找要去的页面"
    >
      <template #extra>
        <el-button @click="router.back()">返回上一页</el-button>
        <el-button type="primary" @click="router.push('/')">返回首页</el-button>
      </template>
    </el-result>
  </div>
</template>

<style scoped>
.error-page {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  background-color: var(--el-bg-color-page);
}
</style>
