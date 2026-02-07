import { useEffect, useState } from 'react'
import { Table, Tag, Button, Card, Statistic, Space, message } from 'antd'
import { homeApi, HomeResponse, TaskWithParentInfo } from '../api/home'
import { dayTaskApi } from '../api/dayTask'
import dayjs from 'dayjs'
import 'dayjs/locale/zh-cn'

dayjs.locale('zh-cn')

export default function Home() {
  const [homeData, setHomeData] = useState<HomeResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [completingTaskId, setCompletingTaskId] = useState<number | null>(null)

  const loadHomeData = async () => {
    try {
      setLoading(true)
      const response = await homeApi.getHome()
      console.log('首页数据:', response)
      setHomeData(response)
    } catch (error) {
      console.error('加载首页数据失败:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadHomeData()
  }, [])

  const handleStartTask = async (taskId: number) => {
    try {
      await dayTaskApi.startDayTask(taskId)
      message.success('已开始执行')
      loadHomeData()
    } catch (error) {
      console.error('开始任务失败:', error)
      message.error('开始执行失败')
    }
  }

  const handleCompleteTask = async (taskId: number) => {
    // 防止重复提交
    if (completingTaskId === taskId) {
      return
    }

    try {
      setCompletingTaskId(taskId)
      await dayTaskApi.completeDayTask(taskId)
      message.success('已完成')
      await loadHomeData()
    } catch (error) {
      console.error('完成任务失败:', error)
      message.error('完成失败')
    } finally {
      setCompletingTaskId(null)
    }
  }

  const handleAbandonTask = async (taskId: number) => {
    try {
      await dayTaskApi.abandonDayTask(taskId)
      message.success('已放弃')
      loadHomeData()
    } catch (error) {
      console.error('放弃任务失败:', error)
      message.error('放弃失败')
    }
  }

  const getStatusText = (status: string) => {
    switch (status) {
      case 'todo':
        return '待办'
      case 'in_progress':
        return '进行中'
      case 'done':
        return '已完成'
      case 'abandoned':
        return '已放弃'
      default:
        return status
    }
  }

  const getCycleTypeText = (type?: string) => {
    if (!type) return ''
    switch (type) {
      case 'daily':
        return '每日'
      case 'weekly':
        return '每周'
      case 'monthly':
        return '每月'
      case 'yearly':
        return '每年'
      default:
        return type
    }
  }

  const getPriorityText = (priority: string) => {
    switch (priority) {
      case 'low':
        return '低'
      case 'medium':
        return '中'
      case 'high':
        return '高'
      default:
        return priority
    }
  }

  const todayColumns = [
    {
      title: '任务',
      key: 'task',
      render: (_: any, record: TaskWithParentInfo) => (
        <div>
          <div style={{ fontWeight: 500 }}>
            {record.parent_task.title}
          </div>
          {record.parent_task.description && (
            <div style={{ fontSize: '12px', color: '#8c8c8c', marginTop: '4px' }}>
              {record.parent_task.description}
            </div>
          )}
        </div>
      )
    },
    {
      title: '类型',
      key: 'type',
      render: (_: any, record: TaskWithParentInfo) => (
        record.parent_task.is_cycle_task ? (
          <Tag color="purple">
            {getCycleTypeText(record.parent_task.cycle_time_type)}周期任务
          </Tag>
        ) : (
          <Tag color="default">普通任务</Tag>
        )
      )
    },
    {
      title: '优先级',
      dataIndex: ['parent_task', 'priority'],
      key: 'priority',
      render: (priority: string) => {
        const colorMap: Record<string, string> = {
          low: 'default',
          medium: 'warning',
          high: 'error',
        }
        return <Tag color={colorMap[priority]}>{getPriorityText(priority)}</Tag>
      }
    },
    {
      title: '截止日期',
      key: 'due_date',
      render: (_: any, record: TaskWithParentInfo) =>
        record.parent_task.due_date
          ? dayjs(record.parent_task.due_date).format('YYYY-MM-DD')
          : '-'
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: TaskWithParentInfo) => (
        <Space>
          {record.status === 'todo' && (
            <Button type="primary" size="small" onClick={() => handleStartTask(record.id)}>
              开始
            </Button>
          )}
          {record.status === 'in_progress' && (
            <>
              <Button
                type="primary"
                size="small"
                onClick={() => handleCompleteTask(record.id)}
                loading={completingTaskId === record.id}
              >
                完成
              </Button>
              <Button size="small" onClick={() => handleAbandonTask(record.id)}>
                放弃
              </Button>
            </>
          )}
          {record.status === 'done' && (
            <Tag color="success">✓ 已完成</Tag>
          )}
          {record.status === 'abandoned' && (
            <Tag>已放弃</Tag>
          )}
        </Space>
      )
    },
  ]

  const upcomingColumns = [
    {
      title: '日期',
      dataIndex: 'date',
      key: 'date',
      render: (date: string) => dayjs(date).format('MM月DD日')
    },
    {
      title: '任务',
      dataIndex: ['parent_task', 'title'],
      key: 'title'
    },
    {
      title: '类型',
      key: 'type',
      render: (_: any, record: TaskWithParentInfo) =>
        record.parent_task.is_cycle_task ? (
          <Tag color="purple">
            {getCycleTypeText(record.parent_task.cycle_time_type)}周期任务
          </Tag>
        ) : null
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const colorMap: Record<string, string> = {
          todo: 'default',
          in_progress: 'processing',
          done: 'success',
        }
        return <Tag color={colorMap[status]}>{getStatusText(status)}</Tag>
      }
    },
  ]

  if (loading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '100vh' }}>
        <span style={{ color: '#8c8c8c' }}>加载中...</span>
      </div>
    )
  }

  if (!homeData) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '100vh' }}>
        <span style={{ color: '#8c8c8c' }}>加载失败</span>
      </div>
    )
  }

  return (
    <div>
      <div style={{ marginBottom: 24 }}>
        <h2 style={{ fontSize: 24, fontWeight: 'bold', marginBottom: 8 }}>
          {dayjs(homeData.date).format('YYYY年MM月DD日 dddd')}
        </h2>
      </div>

      {/* 统计卡片 */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: 16, marginBottom: 24 }}>
        <Card>
          <Statistic title="今日任务总数" value={homeData.stats.total} />
        </Card>
        <Card>
          <Statistic title="已完成" value={homeData.stats.completed} valueStyle={{ color: '#52c41a' }} />
        </Card>
        <Card>
          <Statistic title="完成率" value={homeData.stats.completion_rate.toFixed(1)} suffix="%" valueStyle={{ color: '#1890ff' }} />
        </Card>
      </div>

      {/* 今日任务 - 待完成 */}
      {homeData.today_tasks.filter(t => t.status !== 'done').length > 0 && (
        <Card title="今日任务 - 待完成" style={{ marginBottom: 24 }}>
          <Table
            columns={todayColumns}
            dataSource={homeData.today_tasks.filter(t => t.status !== 'done')}
            rowKey="id"
            loading={loading}
            pagination={false}
          />
        </Card>
      )}

      {/* 今日任务 - 已完成 */}
      {homeData.today_tasks.filter(t => t.status === 'done').length > 0 && (
        <Card title="今日任务 - 已完成" style={{ marginBottom: 24 }}>
          <Table
            columns={todayColumns}
            dataSource={homeData.today_tasks.filter(t => t.status === 'done')}
            rowKey="id"
            loading={loading}
            pagination={false}
          />
        </Card>
      )}

      {/* 即将到来的任务 */}
      {homeData.upcoming_tasks.length > 0 && (
        <Card title="即将到来的任务">
          <Table
            columns={upcomingColumns}
            dataSource={homeData.upcoming_tasks}
            rowKey="id"
            loading={loading}
            pagination={false}
          />
        </Card>
      )}
    </div>
  )
}
