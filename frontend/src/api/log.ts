import { http } from './request'
import type { OperationLog, OperationLogListReq, PageResp } from '@/types'

export function listLogs(params: OperationLogListReq) {
  return http.get<PageResp<OperationLog>>('/logs', { params })
}

/** 删除某个时间（秒级时间戳）之前的操作日志，返回删掉的条数 */
export function clearLogs(before: number) {
  return http.delete<{ deleted: number }>('/logs', { data: { before } })
}
