import apiClient from './axios'
import { Task, TaskStats } from '../types/task'

export const taskApi = {
  getTasks: (params?: { category?: string; status?: string }) => {
    return apiClient.get<Task[]>('/tasks', { params })
  },
  getTask: (id: number) => {
    return apiClient.get<Task>(`/tasks/${id}`)
  },
  createTask: (data: Partial<Task>) => {
    return apiClient.post<Task>('/tasks', data)
  },
  updateTask: (id: number, data: Partial<Task>) => {
    return apiClient.put<Task>(`/tasks/${id}`, data)
  },
  deleteTask: (id: number) => {
    return apiClient.delete(`/tasks/${id}`)
  },
  updateTaskStatus: (id: number, status: string) => {
    return apiClient.patch(`/tasks/${id}/status`, { status })
  },
  updateExpiredTasks: () => {
    return apiClient.post('/tasks/update-expired')
  },
  getStats: () => {
    return apiClient.get<TaskStats>('/stats')
  },
  getChildTasks: (id: number) => {
    return apiClient.get(`/tasks/${id}/children`)
  },
}
