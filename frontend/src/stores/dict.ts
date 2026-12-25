import { reactive } from 'vue'
import { defineStore } from 'pinia'

import { getDictData } from '@/api/dict'
import type { DictItem } from '@/types'

/**
 * 字典数据的缓存。字典很少变，取到之后整个登录期间都放在内存里，各个页面共用；
 * 在字典管理里改了之后调用 refresh 重新取，正在显示这些字典的地方会跟着更新。
 *
 * 取不到的字典（不存在、已停用）记成空数组，不会再请求；请求失败的（后端没连上）不记，下次用到再试。
 * 页面拿到空数组时会用写死的文案兜底。
 */
export const useDictStore = defineStore('dict', () => {
  /** 字典编码到字典项列表 */
  const items = reactive<Record<string, DictItem[]>>({})
  // 同一个编码同时只发一个请求
  const pending = new Map<string, Promise<void>>()
  // 每个编码是第几次请求。refresh 之后，之前发出去的那个请求回来得再晚也不采用
  const attempts = new Map<string, number>()

  /** 取还没有缓存的字典 */
  async function load(codes: string[]) {
    await Promise.all([...new Set(codes)].filter((code) => code).map(loadOne))
  }

  function loadOne(code: string): Promise<void> {
    if (code in items) return Promise.resolve()
    let task = pending.get(code)
    if (!task) {
      const attempt = (attempts.get(code) ?? 0) + 1
      attempts.set(code, attempt)
      task = getDictData([code])
        .then((data) => {
          if (attempts.get(code) === attempt) items[code] = data.data[code]?.list ?? []
        })
        .catch(() => {
          // 错误不提示也不缓存：页面有兜底文案，下次用到会再试
        })
        .finally(() => {
          if (pending.get(code) === task) pending.delete(code)
        })
      pending.set(code, task)
    }
    return task
  }

  /** 重新取这些字典。不传编码时重新取缓存过的全部字典 */
  async function refresh(codes?: string[]) {
    const targets = [...new Set(codes ?? Object.keys(items))].filter((code) => code)
    for (const code of targets) {
      delete items[code]
      pending.delete(code)
    }
    await load(targets)
  }

  return { items, load, refresh }
})
