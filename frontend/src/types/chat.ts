// 聊天相关类型定义

export interface UserSimple {
  id: number
  username: string
  real_name?: string
  avatar?: string
  role: string
}

export interface ChatMessage {
  id: number
  sender_id: number
  receiver_id?: number
  group_id?: number
  content: string
  message_type: 'text' | 'image' | 'file' | 'voice' | 'video' | 'system'
  file_url?: string
  file_name?: string
  file_size?: number
  reply_to_id?: number
  is_read: boolean
  sent_at: string
  created_at: string
  updated_at: string
  sender: UserSimple
  receiver?: UserSimple
  reply_to?: ChatMessage
}

export interface ChatGroup {
  id: number
  name: string
  description?: string
  avatar?: string
  type: 'private' | 'public' | 'system'
  creator_id: number
  member_count: number
  last_message?: ChatMessage
  last_activity_at?: string
  created_at: string
  updated_at: string
  creator: UserSimple
  members?: GroupMember[]
  unread_count?: number
}

export interface GroupMember {
  user_id: number
  group_id: number
  role: 'member' | 'admin' | 'owner'
  joined_at: string
  user: UserSimple
}

export interface ChatConversation {
  id: string
  type: 'private' | 'group'
  other_user?: UserSimple
  group?: ChatGroup
  last_message?: ChatMessage
  unread_count: number
  last_activity_at: string
}

export interface SendMessageForm {
  content: string
  message_type?: string
  receiver_id?: number
  group_id?: number
  reply_to_id?: number
  file?: File
}

export interface MessageQueryParams {
  page?: number
  page_size?: number
  before_id?: number
  after_id?: number
  message_type?: string
  keyword?: string
}

export interface MessageListResponse {
  data: ChatMessage[]
  total: number
  page: number
  page_size: number
  has_more: boolean
}

export interface ConversationListResponse {
  data: ChatConversation[]
  total: number
  unread_total: number
}

export interface CreateGroupForm {
  name: string
  description?: string
  type: string
  member_ids: number[]
}

export interface OnlineUser {
  user_id: number
  username: string
  avatar?: string
  last_seen: string
  status: 'online' | 'offline' | 'away' | 'busy'
}
