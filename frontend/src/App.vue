<script setup lang="ts">
import { RouterView } from 'vue-router'
// 按需引入不包含语言包，中文需要手动引入
import zhCn from 'element-plus/es/locale/lang/zh-cn'

import { useAppStore } from '@/stores/app'

// 界面偏好（暗色模式）是在这个 store 创建时应用到页面上的。布局组件里也会用到它，
// 但登录页和错误页没有布局，所以在这里先创建一次，保证任何页面一打开就是对的
useAppStore()
</script>

<template>
  <ElConfigProvider :locale="zhCn">
    <RouterView />
  </ElConfigProvider>
</template>
