import apiClient from './axios'

export const dayTaskApi = {
  getTodayTasks: () => apiClient.get('/day_tasks/today'),
  getDayTasksByDate: (date: string) => apiClient.get('/day_tasks', { params: { date } }),
  startDayTask: (id: number) => apiClient.post(`/day_tasks/${id}/start`),
  completeDayTask: (id: number) => apiClient.post(`/day_tasks/${id}/complete`),
  abandonDayTask: (id: number) => apiClient.post(`/day_tasks/${id}/abandon`),
  getStats: (date?: string) => apiClient.get('/day_tasks/stats', { params: date ? { date } : {} })
}
export default dayTaskApi