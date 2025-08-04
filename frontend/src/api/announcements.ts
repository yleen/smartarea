// API服务 - 公告相关
import { get, post, put, del } from '@/utils/request'

export interface Announcement {
  id: number
  title: string
  content: string
  type: 'notice' | 'maintenance' | 'activity' | 'emergency'
  status: 'draft' | 'published' | 'archived'
  priority: 'low' | 'medium' | 'high'
  author_id: number
  community_ids: number[]
  tags: string[]
  attachments: Array<{
    name: string
    url: string
    size: number
  }>
  view_count: number
  like_count: number
  is_pinned: boolean
  published_at?: string
  created_at: string
  updated_at: string
}

export interface AnnouncementQuery {
  page?: number
  pageSize?: number
  type?: string
  status?: string
  keyword?: string
  community_id?: number
}

export interface AnnouncementResponse {
  list: Announcement[]
  total: number
  page: number
  pageSize: number
}

// 获取公告列表
export const getAnnouncements = (params?: AnnouncementQuery) => {
  return get<AnnouncementResponse>('/announcements', params)
}

// 获取公告详情
export const getAnnouncementDetail = (id: number) => {
  return get<Announcement>(`/announcements/${id}`)
}

// 创建公告
export const createAnnouncement = (data: Partial<Announcement>) => {
  return post<Announcement>('/announcements', data)
}

// 更新公告
export const updateAnnouncement = (id: number, data: Partial<Announcement>) => {
  return put<Announcement>(`/announcements/${id}`, data)
}

// 删除公告
export const deleteAnnouncement = (id: number) => {
  return del(`/announcements/${id}`)
}

// 置顶/取消置顶公告
export const pinAnnouncement = (id: number, pinned: boolean) => {
  return put(`/announcements/${id}/pin`, { is_pinned: pinned })
}

// 发布/撤回公告
export const publishAnnouncement = (id: number, status: 'published' | 'draft') => {
  return put(`/announcements/${id}/status`, { status })
}
