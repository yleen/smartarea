import { defineStore } from 'pinia'
import { ref } from 'vue'
import { login, logout, getUserProfile } from '@/api/auth'
import { setToken, removeToken, getToken } from '@/utils/auth'
import type { LoginForm, User } from '@/types/auth'

export const useUserStore = defineStore('user', () => {
  const userInfo = ref<User | null>(null)
  const token = ref<string>(getToken() || '')

  // 登录
  const loginAction = async (loginForm: LoginForm) => {
    const { data } = await login(loginForm)
    token.value = data.token
    userInfo.value = data.user
    setToken(data.token)
    return data
  }

  // 获取用户信息
  const getUserInfo = async () => {
    const { data } = await getUserProfile()
    userInfo.value = data
    return data
  }

  // 登出
  const logoutAction = async () => {
    try {
      await logout()
    } finally {
      token.value = ''
      userInfo.value = null
      removeToken()
    }
  }

  // 重置
  const reset = () => {
    token.value = ''
    userInfo.value = null
    removeToken()
  }

  return {
    userInfo,
    token,
    login: loginAction,
    logout: logoutAction,
    getUserInfo,
    reset
  }
})
