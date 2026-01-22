import { useEffect } from 'react'
import { Card, Empty, Button, Space, message } from 'antd'
import { useTaskStore } from '../store/taskStore'

const TaskBoard = () => {
  const { tasks, fetchTasks, updateTask } = useTaskStore()

  useEffect(() => {
    fetchTasks()
  }, [])

  const handleStart = async (id: number) => {
    try {
      await updateTask(id, { status: 'in_progress' })
      message.success('已开始执行')
    } catch (error) {
      message.error('开始执行失败')
    }
  }

  const handleComplete = async (id: number) => {
    try {
      await updateTask(id, { status: 'done' })
      message.success('已完成')
    } catch (error) {
      message.error('完成失败')
    }
  }

  const formatTime = (value?: string) => value ? new Date(value).toLocaleString('zh-CN') : '-'

  const todoTasks = tasks.filter((task) => task.status === 'todo')
  const inProgressTasks = tasks.filter((task) => task.status === 'in_progress')
  const doneTasks = tasks.filter((task) => task.status === 'done')

  return (
    <div>
      <h2>看板视图</h2>
      <div style={{ display: 'flex', gap: 16, marginTop: 24 }}>
        <div style={{ flex: 1, background: '#f5f5f5', padding: 16, borderRadius: 8 }}>
          <h3>待办 ({todoTasks.length})</h3>
          {todoTasks.length > 0 ? todoTasks.map(task => (
            <Card key={task.id} size="small" style={{ marginTop: 8 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span>{task.title}</span>
                <Space>
                  <Button type="primary" size="small" onClick={() => handleStart(task.id!)}>开始执行</Button>
                </Space>
              </div>
              <div style={{ marginTop: 6, fontSize: 12, color: '#888' }}>
                开始时间：{formatTime(task.started_at)}
              </div>
            </Card>
          )) : <Empty />}
        </div>
        <div style={{ flex: 1, background: '#f5f5f5', padding: 16, borderRadius: 8 }}>
          <h3>进行中 ({inProgressTasks.length})</h3>
          {inProgressTasks.length > 0 ? inProgressTasks.map(task => (
            <Card key={task.id} size="small" style={{ marginTop: 8 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span>{task.title}</span>
                <Space>
                  <Button type="primary" size="small" onClick={() => handleComplete(task.id!)}>完成</Button>
                </Space>
              </div>
              <div style={{ marginTop: 6, fontSize: 12, color: '#888' }}>
                开始时间：{formatTime(task.started_at)}
              </div>
            </Card>
          )) : <Empty />}
        </div>
        <div style={{ flex: 1, background: '#f5f5f5', padding: 16, borderRadius: 8 }}>
          <h3>已完成 ({doneTasks.length})</h3>
          {doneTasks.length > 0 ? doneTasks.map(task => (
            <Card key={task.id} size="small" style={{ marginTop: 8 }}>
              <div>{task.title}</div>
              <div style={{ marginTop: 6, fontSize: 12, color: '#888' }}>
                开始时间：{formatTime(task.started_at)}
              </div>
              <div style={{ marginTop: 4, fontSize: 12, color: '#888' }}>
                完成时间：{formatTime(task.finished_at)}
              </div>
            </Card>
          )) : <Empty />}
        </div>
      </div>
    </div>
  )
}

export default TaskBoard
