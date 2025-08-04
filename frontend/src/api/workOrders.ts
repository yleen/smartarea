// API服务 - 工单相关
import { get, post, put, del } from '@/utils/request'

export interface WorkOrder {
  id: number
  title: string
  description: string
  category: 'plumbing' | 'electrical' | 'maintenance' | 'noise' | 'cleaning' | 'other'
  priority: 'low' | 'medium' | 'high' | 'urgent'
  status: 'pending' | 'processing' | 'completed' | 'cancelled'
  resident_id: number
  assigned_staff_id?: number
  community_id: number
  building: string
  unit: string
  contact_phone: string
  attachments: Array<{
    name: string
    url: string
    size: number
  }>
  processing_records: Array<{
    id: number
    content: string
    operator_id: number
    created_at: string
  }>
  completed_at?: string
  created_at: string
  updated_at: string
}

export interface WorkOrderQuery {
  page?: number
  pageSize?: number
  status?: string
  category?: string
  priority?: string
  community_id?: number
  resident_id?: number
  assigned_staff_id?: number
  date_range?: [string, string]
}

export interface WorkOrderResponse {
  list: WorkOrder[]
  total: number
  page: number
  pageSize: number
}

// 获取工单列表
export const getWorkOrders = (params?: WorkOrderQuery) => {
  return get<WorkOrderResponse>('/work-orders', params)
}

// 获取工单详情
export const getWorkOrderDetail = (id: number) => {
  return get<WorkOrder>(`/work-orders/${id}`)
}

// 创建工单
export const createWorkOrder = (data: Partial<WorkOrder>) => {
  return post<WorkOrder>('/work-orders', data)
}

// 更新工单
export const updateWorkOrder = (id: number, data: Partial<WorkOrder>) => {
  return put<WorkOrder>(`/work-orders/${id}`, data)
}

// 删除工单
export const deleteWorkOrder = (id: number) => {
  return del(`/work-orders/${id}`)
}

// 分配工单
export const assignWorkOrder = (id: number, staffId: number) => {
  return put(`/work-orders/${id}/assign`, { assigned_staff_id: staffId })
}

// 更新工单状态
export const updateWorkOrderStatus = (id: number, status: WorkOrder['status']) => {
  return put(`/work-orders/${id}/status`, { status })
}

// 添加处理记录
export const addProcessingRecord = (id: number, content: string) => {
  return post(`/work-orders/${id}/records`, { content })
}
