// API服务 - 通知相关
import { get, post, put, del } from '@/utils/request'

export interface Notification {
  id: number
  title: string
  content: string
  type: 'work_order' | 'announcement' | 'system' | 'chat'
  status: 'unread' | 'read'
  user_id: number
  related_id?: number
  created_at: string
}

export interface NotificationQuery {
  page?: number
  pageSize?: number
  type?: string
  status?: string
}

export interface NotificationResponse {
  list: Notification[]
  total: number
  page: number
  pageSize: number
  unreadCount: number
}

// 获取通知列表
export const getNotifications = (params?: NotificationQuery) => {
  return get<NotificationResponse>('/notifications', params)
}

// 标记通知为已读
export const markNotificationRead = (id: number) => {
  return put(`/notifications/${id}/read`)
}

// 标记所有通知为已读
export const markAllNotificationsRead = () => {
  return put('/notifications/read-all')
}

// 删除通知
export const deleteNotification = (id: number) => {
  return del(`/notifications/${id}`)
}

// 获取未读通知数量
export const getUnreadCount = () => {
  return get<{ count: number }>('/notifications/unread-count')
}
