import { computed, toValue, watch, type ComputedRef, type MaybeRefOrGetter } from 'vue'

import { useDictStore } from '@/stores/dict'
import type { DictItem } from '@/types'

const EMPTY_ITEMS: DictItem[] = []

/**
 * 按编码取字典项，页面显示标签、下拉选项时用。第一次用到时请求，之后走缓存（见 stores/dict.ts）。
 *
 * 字典不存在、已停用或者还没取到时得到空数组，页面应该准备一份写死的文案兜底。
 *
 * 传一个编码，得到它的字典项：
 *
 *   const items = useDict(DICT_CODE.userStatus)
 *   items.value // DictItem[]
 *
 * 传多个编码，得到以编码为键的对象：
 *
 *   const dicts = useDict(DICT_CODE.menuType, DICT_CODE.operationResult)
 *   dicts.value[DICT_CODE.menuType]
 *
 * 编码也可以写成响应式的（比如跟着 props 变），变了会自动重新取。
 */
export function useDict(code: MaybeRefOrGetter<string>): ComputedRef<DictItem[]>
export function useDict<Codes extends readonly string[]>(
  ...codes: Codes
): ComputedRef<Record<Codes[number], DictItem[]>>
export function useDict(...codes: MaybeRefOrGetter<string>[]) {
  const store = useDictStore()
  const resolved = computed(() => codes.map((code) => toValue(code)))

  watch(resolved, (list) => void store.load(list), { immediate: true })

  return computed<DictItem[] | Record<string, DictItem[]>>(() => {
    const list = resolved.value
    const [first] = list
    if (list.length === 1 && first !== undefined) return store.items[first] ?? EMPTY_ITEMS
    return Object.fromEntries(list.map((code) => [code, store.items[code] ?? EMPTY_ITEMS]))
  })
}

/**
 * 把字典变成下拉框的选项（键值转成数字）。字典里一项都没有时用 fallback，
 * 所以筛选条件不会因为字典被停用、被删掉而变得没法选。
 */
export function useDictOptions(
  code: MaybeRefOrGetter<string>,
  fallback: { label: string; value: number }[],
): ComputedRef<{ label: string; value: number }[]> {
  const items = useDict(code)
  return computed(() =>
    items.value.length > 0
      ? items.value.map((item) => ({ label: item.label, value: Number(item.value) }))
      : fallback,
  )
}
