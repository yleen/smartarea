// 工单相关类型定义

export interface WorkOrder {
  id: number
  title: string
  description: string
  type: 'maintenance' | 'complaint' | 'suggestion' | 'cleaning' | 'security' | 'other'
  priority: number
  status: 'pending' | 'processing' | 'completed' | 'rejected' | 'closed'
  category: string
  location?: string
  contact_phone?: string
  expected_time?: string
  creator_id: number
  assignee_id?: number
  community_id?: number
  attachments?: string[]
  tags?: string[]
  urgent_level: number
  estimated_hours?: number
  actual_hours?: number
  closed_at?: string
  completed_at?: string
  created_at: string
  updated_at: string
  creator: UserSimple
  assignee?: UserSimple
  comments?: WorkOrderComment[]
  recent_logs?: WorkOrderLog[]
  comment_count?: number
}

export interface WorkOrderComment {
  id: number
  work_order_id: number
  user_id: number
  content: string
  comment_type: 'comment' | 'solution' | 'feedback'
  is_internal: boolean
  attachments?: string[]
  created_at: string
  updated_at: string
  user: UserSimple
}

export interface WorkOrderLog {
  id: number
  work_order_id: number
  user_id: number
  action: string
  old_value?: string
  new_value?: string
  description: string
  created_at: string
  user: UserSimple
}

export interface WorkOrderNotification {
  id: number
  work_order_id: number
  user_id: number
  type: string
  title: string
  content: string
  is_read: boolean
  read_at?: string
  created_at: string
  work_order: WorkOrderSimple
}

export interface UserSimple {
  id: number
  username: string
  real_name?: string
  avatar?: string
  role: string
}

export interface WorkOrderSimple {
  id: number
  title: string
  type: string
  status: string
  priority: number
}

export interface CreateWorkOrderForm {
  title: string
  description: string
  type: string
  priority: number
  category: string
  location?: string
  contact_phone?: string
  expected_time?: string
  community_id?: number
  attachments?: string[]
  tags?: string[]
  urgent_level: number
  estimated_hours?: number
}

export interface WorkOrderQueryParams {
  page?: number
  page_size?: number
  keyword?: string
  type?: string
  status?: string
  category?: string
  priority?: number
  creator_id?: number
  assignee_id?: number
  community_id?: number
  urgent_level?: number
  start_date?: string
  end_date?: string
  my_work_orders?: boolean
  assigned_to_me?: boolean
}

export interface WorkOrderListResponse {
  data: WorkOrder[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface WorkOrderStats {
  total_count: number
  pending_count: number
  processing_count: number
  completed_count: number
  rejected_count: number
  closed_count: number
  my_created_count: number
  assigned_to_me: number
  avg_process_time: number
  completion_rate: number
}

export interface AssignWorkOrderForm {
  assignee_id: number
  note?: string
}

export interface UpdateWorkOrderStatusForm {
  status: string
  note?: string
  actual_hours?: number
}

export interface CreateWorkOrderCommentForm {
  content: string
  comment_type?: string
  is_internal?: boolean
  attachments?: string[]
}
