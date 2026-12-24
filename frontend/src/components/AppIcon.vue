<script setup lang="ts">
import { computed } from 'vue'
import type { Component } from 'vue'
import * as ElementPlusIcons from '@element-plus/icons-vue'

const props = defineProps<{
  /** 图标名，对应 @element-plus/icons-vue 里的组件名，例如 User */
  name?: string
  size?: number | string
}>()

// 菜单里的图标存的是名字（字符串），这里按名字找到对应的图标组件
const iconMap = ElementPlusIcons as unknown as Record<string, Component>
const icon = computed(() => (props.name ? iconMap[props.name] : undefined))
</script>

<template>
  <el-icon v-if="icon" :size="size">
    <component :is="icon" />
  </el-icon>
</template>
