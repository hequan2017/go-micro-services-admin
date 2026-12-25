import { http } from './request'
import type {
  DictDataResp,
  DictItem,
  DictItemCreateReq,
  DictItemUpdateReq,
  DictType,
  DictTypeCreateReq,
  DictTypeListReq,
  DictTypeUpdateReq,
  PageResp,
} from '@/types'

export function listDictTypes(params: DictTypeListReq) {
  return http.get<PageResp<DictType>>('/dict/types', { params })
}

export function createDictType(data: DictTypeCreateReq) {
  return http.post<{ id: number }>('/dict/types', data)
}

export function updateDictType({ id, ...data }: DictTypeUpdateReq) {
  return http.put<void>(`/dict/types/${id}`, data)
}

export function deleteDictType(id: number) {
  return http.delete<void>(`/dict/types/${id}`)
}

/** 一个字典下的全部字典项，按排序值升序 */
export function listDictItems(typeCode: string) {
  return http.get<{ list: DictItem[] }>('/dict/items', { params: { typeCode } })
}

export function createDictItem(data: DictItemCreateReq) {
  return http.post<{ id: number }>('/dict/items', data)
}

export function updateDictItem({ id, ...data }: DictItemUpdateReq) {
  return http.put<void>(`/dict/items/${id}`, data)
}

export function deleteDictItem(id: number) {
  return http.delete<void>(`/dict/items/${id}`)
}

/**
 * 按编码批量取字典数据，只有启用的字典和启用的字典项。
 * 出错时不弹提示：页面在字典缺失时会用写死的文案兜底
 */
export function getDictData(codes: string[]) {
  return http.get<DictDataResp>('/dict/data', {
    params: { codes: codes.join(',') },
    silent: true,
  })
}
