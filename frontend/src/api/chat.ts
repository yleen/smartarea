// API服务 - 聊天相关
import { get, post } from '@/utils/request'

export interface ChatUser {
  id: number
  username: string
  real_name: string
  avatar: string
  role: string
  online: boolean
}

export interface ChatMessage {
  id: number
  content: string
  sender_id: number
  receiver_id: number
  type: 'text' | 'image' | 'file'
  status: 'sent' | 'delivered' | 'read'
  created_at: string
}

// 获取聊天用户列表
export const getChatUsers = () => {
  return get<ChatUser[]>('/chat/users')
}

// 获取聊天消息
export const getChatMessages = (userId: number, page?: number, pageSize?: number) => {
  return get<ChatMessage[]>('/chat/messages', { userId, page, pageSize })
}

// 发送消息
export const sendMessage = (data: {
  receiver_id: number
  content: string
  type?: 'text' | 'image' | 'file'
}) => {
  return post<ChatMessage>('/chat/messages', data)
}

// 标记消息为已读
export const markMessageRead = (messageId: number) => {
  return post(`/chat/messages/${messageId}/read`)
}
