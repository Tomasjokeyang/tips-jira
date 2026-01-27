export type TaskCategory = 'work' | 'study' | 'exercise'
export type TaskStatus = 'todo' | 'in_progress' | 'done' | 'abandoned' | 'cancelled'
export type TaskPriority = 'low' | 'medium' | 'high'

export interface Task {
  id?: number
  title: string
  description?: string
  category: TaskCategory
  status: TaskStatus
  priority: TaskPriority
  is_cycle_task?: boolean
  cycle_time_type?: string
  cycle_total?: number
  cycle_done?: number
  cycle_failed?: number
  has_started?: boolean
  due_date?: string
  started_at?: string
  finished_at?: string
  completed_at?: string
  created_at?: string
  updated_at?: string
}

export interface TaskStats {
  total: number
  completed: number
  pending: number
}
