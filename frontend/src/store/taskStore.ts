import { create } from 'zustand'
import { Task } from '../types/task'
import { taskApi } from '../api/task'

interface TaskState {
  tasks: Task[]
  loading: boolean
  fetchTasks: () => Promise<void>
  addTask: (task: Partial<Task>) => Promise<void>
  updateTask: (id: number, task: Partial<Task>) => Promise<void>
  deleteTask: (id: number) => Promise<void>
}

export const useTaskStore = create<TaskState>((set) => ({
  tasks: [],
  loading: false,
  fetchTasks: async () => {
    set({ loading: true })
    try {
      const tasks = await taskApi.getTasks() as unknown as Task[]
      set({ tasks, loading: false })
    } catch (error) {
      set({ loading: false })
    }
  },
  addTask: async (task) => {
    await taskApi.createTask(task)
    const tasks = await taskApi.getTasks() as unknown as Task[]
    set({ tasks })
  },
  updateTask: async (id, task) => {
    await taskApi.updateTask(id, task)
    const tasks = await taskApi.getTasks() as unknown as Task[]
    set({ tasks })
  },
  deleteTask: async (id) => {
    await taskApi.deleteTask(id)
    set((state) => ({ tasks: state.tasks.filter((t) => t.id !== id) }))
  },
}))
