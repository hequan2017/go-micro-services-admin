<script setup lang="ts">
import { DICT_CODE, STATUS } from '@/types'

/**
 * 启用 / 停用状态的标签。名称和样式优先取字典（默认是通用启停字典，在字典管理里改了这里就跟着变），
 * 字典里没有对应项时用这里的写死文案：enabledText / disabledText，启用绿色、停用灰色。
 */
const props = withDefaults(
  defineProps<{
    status: number
    enabledText?: string
    disabledText?: string
    /** 要用的字典编码。含义不是普通启停的页面传自己的字典，例如文章状态 */
    dictCode?: string
  }>(),
  { enabledText: '启用', disabledText: '禁用', dictCode: DICT_CODE.normalDisable },
)
</script>

<template>
  <!-- 不是启用的一律按停用显示 -->
  <DictTag
    :code="props.dictCode"
    :value="props.status === STATUS.enabled ? STATUS.enabled : STATUS.disabled"
    :fallback="[
      { label: props.enabledText, value: String(STATUS.enabled), tagType: 'success' },
      { label: props.disabledText, value: String(STATUS.disabled), tagType: 'info' },
    ]"
  />
</template>
