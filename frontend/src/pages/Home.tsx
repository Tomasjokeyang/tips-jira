import React, { useEffect, useState } from 'react'
import { Table, Button, Space, message, Card } from 'antd'
import dayTaskApi from '../api/dayTask'
import type { ColumnsType } from 'antd/es/table'

// 如果项目里没有 DayTask 类型，请先在 types 中添加类型定义，下面临时用 any
type DayTask = any

const Home: React.FC = () => {
  const [tasks, setTasks] = useState<DayTask[]>([])
  const [loading, setLoading] = useState(false)
  const [stats, setStats] = useState<Record<string, number>>({})

  const fetchTasks = async () => {
    setLoading(true)
    try {
      const res = await dayTaskApi.getTodayTasks()
      setTasks(res.data || [])
      const statRes = await dayTaskApi.getStats()
      setStats(statRes.data?.stats || {})
    } catch (err: any) {
      message.error(err?.message || '获取今日任务失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchTasks()
  }, [])

  const handleStart = async (id: number) => {
    try {
      await dayTaskApi.startDayTask(id)
      message.success('已开始')
      fetchTasks()
    } catch (err: any) {
      message.error(err?.message || '开始失败')
    }
  }

  const handleComplete = async (id: number) => {
    try {
      await dayTaskApi.completeDayTask(id)
      message.success('已完成')
      fetchTasks()
    } catch (err: any) {
      message.error(err?.message || '完成失败')
    }
  }

  const columns: ColumnsType<DayTask> = [
    {
      title: '任务标题',
      dataIndex: ['ParentTask', 'Title'] as any,
      key: 'title',
      render: (_: any, record) => record.ParentTask?.Title || `任务 #${record.ID}`
    },
    {
      title: '状态',
      dataIndex: 'Status',
      key: 'status',
      render: (s) => s
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record) => (
        <Space>
          <Button type="primary" onClick={() => handleStart(record.ID)}>开始</Button>
          <Button onClick={() => handleComplete(record.ID)}>完成</Button>
        </Space>
      ),
    },
  ]

  return (
    <div style={{ padding: 24 }}>
      <Card style={{ marginBottom: 16 }}>
        <div>
          今日统计: {' '}
          {Object.entries(stats).length === 0 ? '暂无' :
            Object.entries(stats).map(([k, v]) => `${k}: ${v}`).join('  |  ')
          }
        </div>
      </Card>
      <Card>
        <Table rowKey="ID" columns={columns} dataSource={tasks} loading={loading} />
      </Card>
    </div>
  )
}

export default Home