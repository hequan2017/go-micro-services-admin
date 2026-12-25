import { http } from './request'
import type { DashboardSummaryResp } from '@/types'

/** 首页的统计数字 */
export function getSummary() {
  return http.get<DashboardSummaryResp>('/dashboard/summary')
}
