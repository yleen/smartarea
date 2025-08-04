// API服务 - 社区相关
import { get } from '@/utils/request'

export interface Community {
  id: number
  name: string
  address: string
  buildings: number
  units: number
  manager_id: number
  created_at: string
}

// 获取社区列表
export const getCommunities = () => {
  return get<Community[]>('/communities')
}

// 获取社区详情
export const getCommunityDetail = (id: number) => {
  return get<Community>(`/communities/${id}`)
}
