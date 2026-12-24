<script setup lang="ts">
import { computed } from 'vue'

import { STATUS } from '@/types'
import type { Menu } from '@/types'
import { joinPath } from '@/utils/path'

const props = defineProps<{
  menu: Menu
  /** 上一级的完整路径；顶级菜单不传 */
  parentPath?: string
}>()

// 子菜单的 path 是相对路径，要接在上级路径后面才是完整地址
const fullPath = computed(() => joinPath(props.parentPath ?? '', props.menu.path))
const children = computed(() =>
  (props.menu.children ?? []).filter((child) => child.status === STATUS.enabled),
)
</script>

<template>
  <!-- 目录：可以展开 -->
  <el-sub-menu v-if="children.length" :index="fullPath">
    <template #title>
      <AppIcon :name="menu.icon" />
      <span>{{ menu.name }}</span>
    </template>
    <SidebarMenuItem
      v-for="child in children"
      :key="child.id"
      :menu="child"
      :parent-path="fullPath"
    />
  </el-sub-menu>

  <!-- 菜单：点击跳转 -->
  <el-menu-item v-else :index="fullPath">
    <AppIcon :name="menu.icon" />
    <template #title>{{ menu.name }}</template>
  </el-menu-item>
</template>
