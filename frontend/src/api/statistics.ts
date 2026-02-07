import apiClient from './axios'

export interface DailyStats {
  date: string
  completed: number
  failed: number
  cancelled: number
  started: number
  total: number
}

export interface MonthlyStats {
  month: string
  total: number
  completed: number
  failed: number
  cancelled: number
  started: number
}

export interface OverviewStats {
  total_tasks: number
  completed_tasks: number
  in_progress_tasks: number
  failed_tasks: number
  cancelled_tasks: number
  completion_rate: number
}

export interface CategoryStats {
  category: string
  count: number
}

export interface PriorityStats {
  priority: string
  count: number
}

export const statisticsApi = {
  // 获取每日统计
  getDailyStats: (params: { start_date: string; end_date: string; task_type?: string }) => {
    return apiClient.get<DailyStats[]>('/statistics/daily', { params })
  },

  // 获取月度统计
  getMonthlyStats: (params: { year?: number; task_type?: string }) => {
    return apiClient.get<MonthlyStats[]>('/statistics/monthly', { params })
  },

  // 获取概览统计
  getOverviewStats: (params?: { start_date?: string; end_date?: string; task_type?: string }) => {
    return apiClient.get<OverviewStats>('/statistics/overview', { params })
  },

  // 获取类别统计
  getCategoryStats: (params?: { start_date?: string; end_date?: string; task_type?: string }) => {
    return apiClient.get<CategoryStats[]>('/statistics/category', { params })
  },

  // 获取优先级统计
  getPriorityStats: (params?: { start_date?: string; end_date?: string; task_type?: string }) => {
    return apiClient.get<PriorityStats[]>('/statistics/priority', { params })
  },
}
