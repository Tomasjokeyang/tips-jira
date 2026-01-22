import apiClient from './axios'
import { LoginRequest, RegisterRequest, LoginResponse, User } from '../types/user'

export const authApi = {
  login: (data: LoginRequest) => {
    return apiClient.post<LoginResponse>('/auth/login', data)
  },
  
  register: (data: RegisterRequest) => {
    return apiClient.post<User>('/auth/register', data)
  },
  
  getProfile: () => {
    return apiClient.get<User>('/profile')
  },
}
