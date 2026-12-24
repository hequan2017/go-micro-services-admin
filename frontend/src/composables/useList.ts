import { onMounted, reactive, ref, watch } from 'vue'
import type { Ref } from 'vue'

import type { PageReq, PageResp } from '@/types'

/**
 * 列表页的通用状态：分页、筛选条件、加载中。
 *
 * 翻页、改每页条数会自动重新请求；改了筛选条件后调用 search()。
 * 请求失败不用处理：错误已经由请求拦截器统一提示。
 */
export function useList<T, F extends object>(
  fetcher: (params: F & PageReq) => Promise<PageResp<T>>,
  defaultFilters: F,
) {
  const list = ref<T[]>([]) as Ref<T[]>
  const total = ref(0)
  const loading = ref(false)
  const page = ref(1)
  const pageSize = ref(10)
  const filters = reactive<F>({ ...defaultFilters })

  async function load() {
    loading.value = true
    try {
      // filters 经 reactive 包装后类型和 F 对不上，这里断言回去
      const params = { ...filters, page: page.value, pageSize: pageSize.value } as F & PageReq
      const data = await fetcher(params)
      // 当前页已经没有数据时（比如删掉了最后一页唯一的一条），退到最后一个有数据的页
      const lastPage = Math.max(1, Math.ceil(data.total / pageSize.value))
      if (data.list.length === 0 && page.value > lastPage) {
        page.value = lastPage // 页码变了会触发下面的 watch 重新请求
        return
      }
      list.value = data.list
      total.value = data.total
    } catch {
      // 已由请求拦截器提示，这里只需要让页面恢复到可操作状态
    } finally {
      loading.value = false
    }
  }

  /** 改了筛选条件后调用：回到第一页再查询 */
  function search() {
    // 页码本来就不是 1 时，改页码会触发下面的 watch，不用再请求一次
    if (page.value !== 1) page.value = 1
    else void load()
  }

  /** 清空筛选条件并重新查询 */
  function resetFilters() {
    Object.assign(filters, defaultFilters)
    search()
  }

  watch([page, pageSize], () => void load())
  onMounted(() => void load())

  return { list, total, loading, page, pageSize, filters, load, search, resetFilters }
}
