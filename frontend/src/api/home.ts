import apiClient from './axios'

export interface ParentTaskInfo {
  id: number
  title: string
  description: string
  category: string
  priority: string
  is_cycle_task: boolean
  cycle_time_type?: string
  due_date?: string
  started_at?: string
  completed_at?: string
  status: string
}

export interface TaskWithParentInfo {
  id: number
  date: string
  status: string
  completed_at?: string
  parent_task: ParentTaskInfo
}

export interface HomeStats {
  total: number
  completed: number
  pending: number
  completion_rate: number
}

export interface HomeResponse {
  date: string
  today_tasks: TaskWithParentInfo[]
  stats: HomeStats
  upcoming_tasks: TaskWithParentInfo[]
}

export const homeApi = {
  getHome: () => apiClient.get<HomeResponse>('/home')
}

export default homeApi
