<script setup lang="ts">
import { RouterView } from 'vue-router'
// 按需引入不包含语言包，中文需要手动引入
import zhCn from 'element-plus/es/locale/lang/zh-cn'
</script>

<template>
  <ElConfigProvider :locale="zhCn">
    <RouterView />
  </ElConfigProvider>
</template>
