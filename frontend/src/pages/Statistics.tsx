import { useEffect, useState } from 'react'
import { Card, Row, Col, Statistic } from 'antd'
import { taskApi } from '../api/task'
import { TaskStats } from '../types/task'

const Statistics = () => {
  const [stats, setStats] = useState<TaskStats>({ total: 0, completed: 0, pending: 0 })

  useEffect(() => {
    const fetchStats = async () => {
      try {
        const data = await taskApi.getStats() as unknown as TaskStats
        setStats(data)
      } catch (error) {
        console.error(error)
      }
    }
    fetchStats()
  }, [])

  return (
    <div>
      <h2>数据统计</h2>
      <Row gutter={16} style={{ marginTop: 24 }}>
        <Col span={8}>
          <Card><Statistic title="总任务数" value={stats.total} /></Card>
        </Col>
        <Col span={8}>
          <Card><Statistic title="已完成" value={stats.completed} valueStyle={{ color: '#52c41a' }} /></Card>
        </Col>
        <Col span={8}>
          <Card><Statistic title="待完成" value={stats.pending} valueStyle={{ color: '#faad14' }} /></Card>
        </Col>
      </Row>
    </div>
  )
}

export default Statistics
