export interface User {
  id: number
  username: string
  email: string
  nickname: string
  avatar?: string
  created_at: string
}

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
  user: User
}
