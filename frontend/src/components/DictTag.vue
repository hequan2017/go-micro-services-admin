<script setup lang="ts">
import { computed } from 'vue'

import { useDict } from '@/composables/useDict'
import type { DictItem, TagType } from '@/types'

/**
 * 按字典把一个值显示成标签。先在字典里按键值找，找不到再用 fallback（页面写死的文案），
 * 还找不到就原样显示这个值。所以字典还没建、被停用或者被删了，页面也不会空掉。
 */
const props = defineProps<{
  /** 字典编码 */
  code: string
  /** 要显示的值。字典项的键值是字符串，这里按字符串比较 */
  value: string | number | null | undefined
  /** 字典里没有这一项时用的文案，和字典项的结构相同 */
  fallback?: Pick<DictItem, 'label' | 'value' | 'tagType'>[]
}>()

const items = useDict(() => props.code)

const item = computed(() => {
  const value = String(props.value ?? '')
  return (
    items.value.find((i) => i.value === value) ?? props.fallback?.find((i) => i.value === value)
  )
})
const label = computed(() => item.value?.label ?? String(props.value ?? ''))
// 空字符串表示显示成普通文字，转成 undefined，配合下面的 v-if
const tagType = computed(() => (item.value?.tagType || undefined) as TagType | undefined)
</script>

<template>
  <el-tag v-if="tagType" :type="tagType" size="small">{{ label }}</el-tag>
  <span v-else>{{ label }}</span>
</template>
