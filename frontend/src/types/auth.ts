// 用户相关类型定义

export interface User {
  id: number
  username: string
  email: string
  phone?: string
  avatar?: string
  real_name?: string
  role: 'admin' | 'manager' | 'user'
  status: number
  last_login_at?: string
  login_count: number
  created_at: string
  updated_at: string
}

export interface LoginForm {
  username: string
  password: string
}

export interface RegisterForm {
  username: string
  email: string
  phone?: string
  password: string
  real_name?: string
}

export interface LoginResponse {
  token: string
  expires_in: number
  user: User
}

export interface UpdateProfileForm {
  email: string
  phone?: string
  real_name?: string
  avatar?: string
}

export interface ChangePasswordForm {
  old_password: string
  new_password: string
  confirm_password: string
}
