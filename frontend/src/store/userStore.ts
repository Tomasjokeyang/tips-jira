import { create } from 'zustand'
import { User, LoginRequest, RegisterRequest } from '../types/user'
import { authApi } from '../api/auth'
import type { LoginWithCodeRequest, RegisterWithCodeRequest } from '../api/auth'

interface UserState {
  user: User | null
  token: string | null
  isAuthenticated: boolean
  login: (data: LoginRequest) => Promise<void>
  register: (data: RegisterRequest) => Promise<void>
  loginWithEmailCode: (data: LoginWithCodeRequest) => Promise<void>
  registerWithEmailCode: (data: RegisterWithCodeRequest) => Promise<void>
  logout: () => void
  loadUser: () => void
}

export const useUserStore = create<UserState>((set) => ({
  user: null,
  token: null,
  isAuthenticated: false,

  // 登录
  login: async (data: LoginRequest) => {
    const response = await authApi.login(data) as any
    const { token, user } = response

    localStorage.setItem('token', token)
    localStorage.setItem('user', JSON.stringify(user))

    set({ user, token, isAuthenticated: true })
  },

  // 注册
  register: async (data: RegisterRequest) => {
    await authApi.register(data)
  },

  // 邮箱验证码登录
  loginWithEmailCode: async (data: LoginWithCodeRequest) => {
    const response = await authApi.loginWithCode(data) as any
    const { token, user } = response

    localStorage.setItem('token', token)
    localStorage.setItem('user', JSON.stringify(user))

    set({ user, token, isAuthenticated: true })
  },

  // 邮箱验证码注册
  registerWithEmailCode: async (data: RegisterWithCodeRequest) => {
    await authApi.registerWithCode(data)
  },

  // 登出
  logout: () => {
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    set({ user: null, token: null, isAuthenticated: false })
  },

  // 加载用户信息（从 localStorage）
  loadUser: () => {
    const token = localStorage.getItem('token')
    const userStr = localStorage.getItem('user')

    if (token && userStr) {
      try {
        const user = JSON.parse(userStr)
        set({ user, token, isAuthenticated: true })
      } catch (error) {
        console.error('加载用户信息失败:', error)
        localStorage.removeItem('token')
        localStorage.removeItem('user')
      }
    }
  },
}))
