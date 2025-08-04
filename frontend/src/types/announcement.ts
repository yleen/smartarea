// 公告相关类型定义

export interface Announcement {
  id: number
  title: string
  content: string
  summary?: string
  type: 'notice' | 'urgent' | 'activity' | 'maintenance'
  status: 'draft' | 'published' | 'archived'
  priority: number
  is_pinned: boolean
  view_count: number
  publisher_id: number
  community_id?: number
  attachments?: string[]
  tags?: string[]
  published_at?: string
  expires_at?: string
  created_at: string
  updated_at: string
  publisher: UserSimple
}

export interface CreateAnnouncementForm {
  title: string
  content: string
  summary?: string
  type: string
  priority: number
  is_pinned?: boolean
  community_id?: number
  attachments?: string[]
  tags?: string[]
  expires_at?: string
}

export interface AnnouncementQueryParams {
  page?: number
  page_size?: number
  keyword?: string
  type?: string
  status?: string
  is_pinned?: boolean
  community_id?: number
  start_date?: string
  end_date?: string
}

export interface AnnouncementListResponse {
  data: Announcement[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface AnnouncementStats {
  total_count: number
  published_count: number
  draft_count: number
  archived_count: number
  total_views: number
  avg_views: number
}

export interface UserSimple {
  id: number
  username: string
  real_name?: string
  avatar?: string
  role: string
}
