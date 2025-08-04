// API服务 - 统计数据相关
import { get } from '@/utils/request'

export interface DashboardStats {
  announcements: {
    total: number
    published: number
    draft: number
    thisMonth: number
  }
  workOrders: {
    total: number
    pending: number
    processing: number
    completed: number
    thisMonth: number
  }
  users: {
    total: number
    residents: number
    staff: number
    managers: number
    admins: number
    activeThisMonth: number
  }
  communities: {
    total: number
    buildings: number
    units: number
  }
}

// 获取仪表板统计数据
export const getDashboardStats = () => {
  return get<DashboardStats>('/statistics/dashboard')
}
