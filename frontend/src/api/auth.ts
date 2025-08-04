// 认证相关API接口
import request from '@/utils/request'
import type { LoginForm, LoginResponse, UserInfo } from '@/types/user'

// 用户登录
export const login = (data: LoginForm): Promise<LoginResponse> => {
  return request.post('/api/v1/auth/login', data)
}

// 用户退出登录
export const logout = (): Promise<void> => {
  return request.post('/api/v1/auth/logout')
}

// 获取用户信息
export const getUserProfile = (): Promise<UserInfo> => {
  return request.get('/api/user/profile')
}

// 获取用户信息（别名）
export const getUserInfo = (): Promise<UserInfo> => {
  return request.get('/api/v1/auth/user-info')
}

// 用户注册
export const register = (data: any): Promise<any> => {
  return request.post('/api/auth/register', data)
}

// 刷新Token
export const refreshToken = (): Promise<LoginResponse> => {
  return request.post('/api/auth/refresh')
}

// 修改密码
export const changePassword = (data: {
  old_password: string
  new_password: string
}): Promise<void> => {
  return request.post('/api/user/change-password', data)
}

// 更新用户信息
export const updateProfile = (data: Partial<UserInfo>): Promise<UserInfo> => {
  return request.put('/api/user/profile', data)
}

// 上传头像
export const uploadAvatar = (file: File): Promise<{ url: string }> => {
  const formData = new FormData()
  formData.append('avatar', file)
  return request.post('/api/user/avatar', formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}
