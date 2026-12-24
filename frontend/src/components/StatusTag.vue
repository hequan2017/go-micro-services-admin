<script setup lang="ts">
import { computed } from 'vue'

import { STATUS } from '@/types'

const props = withDefaults(
  defineProps<{
    status: number
    enabledText?: string
    disabledText?: string
  }>(),
  { enabledText: '启用', disabledText: '禁用' },
)

const enabled = computed(() => props.status === STATUS.enabled)
</script>

<template>
  <el-tag :type="enabled ? 'success' : 'info'" size="small">
    {{ enabled ? enabledText : disabledText }}
  </el-tag>
</template>
