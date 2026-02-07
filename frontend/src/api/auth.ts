import apiClient from './axios'

export interface LoginRequest {
  username: string
  password: string
}

export interface RegisterRequest {
  username: string
  email: string
  password: string
  nickname?: string
}

export interface LoginResponse {
  token: string
  user: {
    id: number
    username: string
    email: string
    nickname?: string
  }
}

export interface SendCodeResponse {
  message: string
}

export interface RegisterWithCodeRequest {
  username: string
  email: string
  code: string
  password: string
  nickname?: string
}

export interface LoginWithCodeRequest {
  email: string
  code: string
}

export const authApi = {
  // 用户名密码登录
  login: (data: LoginRequest) => {
    return apiClient.post<LoginResponse>('/auth/login', data)
  },

  // 用户名密码注册
  register: (data: RegisterRequest) => {
    return apiClient.post('/auth/register', data)
  },

  // 发送验证码
  sendCode: (data: { email: string; type: 'register' | 'login' }) => {
    return apiClient.post<SendCodeResponse>('/auth/send-code', data)
  },

  // 邮箱验证码注册
  registerWithCode: (data: RegisterWithCodeRequest) => {
    return apiClient.post('/auth/register-with-code', data)
  },

  // 邮箱验证码登录
  loginWithCode: (data: LoginWithCodeRequest) => {
    return apiClient.post('/auth/login-with-code', data)
  },
}
