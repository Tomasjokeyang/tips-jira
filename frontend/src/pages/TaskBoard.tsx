import { useEffect, useState } from 'react'
import { Card, Empty, Button, Modal, Descriptions, Tag, Progress } from 'antd'
import { useTaskStore } from '../store/taskStore'
import { Task } from '../types/task'
import { taskApi } from '../api/task'

const TaskBoard = () => {
  const { tasks, fetchTasks } = useTaskStore()
  const [detailModalVisible, setDetailModalVisible] = useState(false)
  const [selectedTask, setSelectedTask] = useState<Task | null>(null)

  useEffect(() => {
    fetchTasks()
    // 页面加载时自动更新过期任务
    taskApi.updateExpiredTasks().catch(err => {
      console.error('更新过期任务失败:', err)
    })
  }, [])

  const handleViewDetail = (task: Task) => {
    setSelectedTask(task)
    setDetailModalVisible(true)
  }

  const formatTime = (value?: string) => value ? new Date(value).toLocaleString('zh-CN') : '-'

  const getTaskStatus = (task: Task): string => {
    const now = new Date()
    const isExpired = task.due_date ? new Date(task.due_date) < now : false

    if (task.status === 'todo') {
      if (isExpired) {
        return task.has_started ? '未完成' : '未开始'
      }
      return '待办'
    } else if (task.status === 'in_progress') {
      return '进行中'
    } else if (task.status === 'done') {
      return '完成'
    } else if (task.status === 'abandoned') {
      return '放弃'
    } else if (task.status === 'cancelled') {
      return '作废'
    }
    return '未知'
  }

  // 按状态分组任务
  const todoTasks = tasks.filter((task) => {
    const now = new Date()
    const isExpired = task.due_date ? new Date(task.due_date) < now : false
    return task.status === 'todo' && !isExpired && !task.has_started
  })

  const inProgressTasks = tasks.filter((task) => task.status === 'in_progress')
  const doneTasks = tasks.filter((task) => task.status === 'done')
  const abandonedTasks = tasks.filter((task) => task.status === 'abandoned')

  // 失败任务: 包含未开始和未完成
  const failedTasks = tasks.filter((task) => {
    const now = new Date()
    const isExpired = task.due_date ? new Date(task.due_date) < now : false
    return task.status === 'todo' && isExpired
  })

  const cancelledTasks = tasks.filter((task) => task.status === 'cancelled')

  const TaskCard = ({ task, showStatus }: { task: Task; showStatus?: boolean }) => (
    <Card key={task.id} size="small" style={{ marginTop: 8 }}>
      <div>
        {showStatus && (
          <Tag
            color={task.has_started ? '#ff4d4f' : '#999'}
            style={{ marginBottom: 4 }}
          >
            {task.has_started ? '未完成' : '未开始'}
          </Tag>
        )}
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <div style={{ fontWeight: 500 }}>{task.title}</div>
          <Button type="default" size="small" onClick={() => handleViewDetail(task)}>详情</Button>
        </div>
        {task.description && (
          <div style={{ marginTop: 4, fontSize: 12, color: '#888' }}>
            {task.description.length > 30 ? task.description.substring(0, 30) + '...' : task.description}
          </div>
        )}
      </div>
      <div style={{ marginTop: 6, fontSize: 12, color: '#888' }}>
        <div>截止日期：{task.due_date ? new Date(task.due_date).toLocaleString('zh-CN') : '-'}</div>
        {task.started_at && <div>开始时间：{formatTime(task.started_at)}</div>}
        {task.finished_at && <div>完成时间：{formatTime(task.finished_at)}</div>}
      </div>
    </Card>
  )

  const BoardColumn = ({ title, tasks: columnTasks, color, showStatus }: { title: string; tasks: Task[]; color: string; showStatus?: boolean }) => (
    <div style={{ flex: 1, background: '#f5f5f5', padding: 16, borderRadius: 8, minWidth: 240 }}>
      <h3 style={{ color, marginBottom: 12 }}>{title} ({columnTasks.length})</h3>
      {columnTasks.length > 0 ? columnTasks.map(task => (
        <TaskCard key={task.id} task={task} showStatus={showStatus} />
      )) : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} />}
    </div>
  )

  return (
    <div>
      <h2>看板视图</h2>
      <div style={{ display: 'flex', gap: 16, marginTop: 24, overflowX: 'auto', paddingBottom: 16 }}>
        <BoardColumn title="待办" tasks={todoTasks} color="#1890ff" />
        <BoardColumn title="进行中" tasks={inProgressTasks} color="#fa8c16" />
        <BoardColumn title="完成" tasks={doneTasks} color="#52c41a" />
        <BoardColumn title="放弃" tasks={abandonedTasks} color="#faad14" />
        <BoardColumn
          title="失败"
          tasks={failedTasks}
          color="#ff4d4f"
          showStatus={true}
        />
        <BoardColumn title="作废" tasks={cancelledTasks} color="#d9d9d9" />
      </div>

      {/* 详情模态框 */}
      <Modal
        title="任务详情"
        open={detailModalVisible}
        onCancel={() => setDetailModalVisible(false)}
        footer={[
          <Button key="close" onClick={() => setDetailModalVisible(false)}>
            关闭
          </Button>
        ]}
        width={600}
      >
        {selectedTask && (
          <Descriptions column={1} bordered>
            <Descriptions.Item label="标题">{selectedTask.title}</Descriptions.Item>
            <Descriptions.Item label="类别">
              <Tag color={
                selectedTask.category === 'work' ? 'blue' :
                selectedTask.category === 'study' ? 'green' : 'orange'
              }>
                {selectedTask.category === 'work' ? '工作' :
                 selectedTask.category === 'study' ? '学习' : '锻炼'}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="状态">
              <Tag color={
                selectedTask.status === 'todo' ? 'default' :
                selectedTask.status === 'in_progress' ? 'processing' :
                selectedTask.status === 'done' ? 'success' :
                selectedTask.status === 'abandoned' ? 'warning' : 'default'
              }>
                {getTaskStatus(selectedTask)}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="优先级">
              <Tag color={
                selectedTask.priority === 'low' ? 'default' :
                selectedTask.priority === 'medium' ? 'warning' : 'error'
              }>
                {selectedTask.priority === 'low' ? '低' :
                 selectedTask.priority === 'medium' ? '中' : '高'}
              </Tag>
            </Descriptions.Item>
            {selectedTask.is_cycle_task && (
              <Descriptions.Item label="周期任务">
                <Tag color="purple">
                  {selectedTask.cycle_time_type === 'daily' ? '每日' :
                   selectedTask.cycle_time_type === 'weekly' ? '每周' :
                   selectedTask.cycle_time_type === 'monthly' ? '每月' : '每年'}
                </Tag>
              </Descriptions.Item>
            )}
            {selectedTask.is_cycle_task && (
              <Descriptions.Item label="进度">
                <div>
                  <div>
                    <Progress
                      percent={(selectedTask.cycle_total || 0) > 0 ? Math.round((((selectedTask.cycle_done || 0) + (selectedTask.cycle_failed || 0)) / (selectedTask.cycle_total || 0)) * 100) : 0}
                      format={() => `${(selectedTask.cycle_done || 0) + (selectedTask.cycle_failed || 0)}/${selectedTask.cycle_total || '∞'}`}
                      size="small"
                      status={selectedTask.status === 'done' ? 'success' : 'active'}
                    />
                  </div>
                  <div style={{ fontSize: '14px', marginTop: '8px' }}>
                    <span style={{ color: '#52c41a', fontWeight: 'bold' }}>成功: {selectedTask.cycle_done || 0}</span>
                    {(selectedTask.cycle_failed || 0) > 0 && (
                      <span style={{ color: '#ff4d4f', fontWeight: 'bold', marginLeft: '16px' }}>失败: {selectedTask.cycle_failed || 0}</span>
                    )}
                  </div>
                </div>
              </Descriptions.Item>
            )}
            <Descriptions.Item label="截止日期">
              {selectedTask.due_date ? new Date(selectedTask.due_date).toLocaleString('zh-CN') : '-'}
            </Descriptions.Item>
            <Descriptions.Item label="开始时间">
              {selectedTask.started_at ? new Date(selectedTask.started_at).toLocaleString('zh-CN') : '-'}
            </Descriptions.Item>
            <Descriptions.Item label="完成时间">
              {selectedTask.finished_at ? new Date(selectedTask.finished_at).toLocaleString('zh-CN') : '-'}
            </Descriptions.Item>
            <Descriptions.Item label="创建时间">
              {selectedTask.created_at ? new Date(selectedTask.created_at).toLocaleString('zh-CN') : '-'}
            </Descriptions.Item>
            <Descriptions.Item label="描述">
              {selectedTask.description || '-'}
            </Descriptions.Item>
          </Descriptions>
        )}
      </Modal>
    </div>
  )
}

export default TaskBoard
