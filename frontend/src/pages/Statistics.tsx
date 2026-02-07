import { useEffect, useState } from 'react'
import { Card, Radio, DatePicker, Spin, Row, Col, Statistic, Empty, message } from 'antd'
import { Line, Column } from '@ant-design/plots'
import type { Dayjs } from 'dayjs'
import dayjs from 'dayjs'
import weekOfYear from 'dayjs/plugin/weekOfYear'
import weekday from 'dayjs/plugin/weekday'
import { statisticsApi, DailyStats, MonthlyStats } from '../api/statistics'

dayjs.extend(weekOfYear)
dayjs.extend(weekday)

const { RangePicker } = DatePicker

const Statistics = () => {
  const [taskType, setTaskType] = useState<'parent' | 'child'>('parent')
  const [dimension, setDimension] = useState<'week' | 'month' | 'year'>('month')
  const [dateRange, setDateRange] = useState<[Dayjs, Dayjs]>([
    dayjs().startOf('month'),
    dayjs().endOf('month')
  ])
  const [loading, setLoading] = useState(false)
  const [dailyStats, setDailyStats] = useState<DailyStats[]>([])
  const [monthlyStats, setMonthlyStats] = useState<MonthlyStats[]>([])
  const [categoryStats, setCategoryStats] = useState<any[]>([])
  const [priorityStats, setPriorityStats] = useState<any[]>([])
  const [overviewStats, setOverviewStats] = useState({
    totalTasks: 0,
    completedTasks: 0,
    inProgressTasks: 0,
    failedTasks: 0,
    cancelledTasks: 0,
    completionRate: 0
  })

  useEffect(() => {
    fetchStatistics()
  }, [taskType, dimension, dateRange])

  const fetchStatistics = async () => {
    setLoading(true)
    try {
      // 获取每日统计
      console.log('Fetching daily stats...')
      const dailyRes = await statisticsApi.getDailyStats({
        start_date: dateRange[0].format('YYYY-MM-DD'),
        end_date: dateRange[1].format('YYYY-MM-DD'),
        task_type: taskType
      })
      console.log('Daily stats response:', dailyRes)
      setDailyStats(dailyRes || [])

      // 获取月度统计
      console.log('Fetching monthly stats...')
      const monthlyRes = await statisticsApi.getMonthlyStats({
        year: dayjs().year(),
        task_type: taskType
      })
      console.log('Monthly stats response:', monthlyRes)
      setMonthlyStats(monthlyRes || [])

      // 获取概览统计 - 添加时间范围参数
      console.log('Fetching overview stats...')
      const overviewRes = await statisticsApi.getOverviewStats({
        start_date: dateRange[0].format('YYYY-MM-DD'),
        end_date: dateRange[1].format('YYYY-MM-DD'),
        task_type: taskType
      })
      console.log('Overview stats response:', overviewRes)
      setOverviewStats({
        totalTasks: overviewRes.total_tasks || 0,
        completedTasks: overviewRes.completed_tasks || 0,
        inProgressTasks: overviewRes.in_progress_tasks || 0,
        failedTasks: overviewRes.failed_tasks || 0,
        cancelledTasks: overviewRes.cancelled_tasks || 0,
        completionRate: overviewRes.completion_rate || 0
      })

      // 获取类别统计 - 添加时间范围参数
      console.log('Fetching category stats...')
      const categoryRes = await statisticsApi.getCategoryStats({
        start_date: dateRange[0].format('YYYY-MM-DD'),
        end_date: dateRange[1].format('YYYY-MM-DD'),
        task_type: taskType
      })
      console.log('Category stats response:', categoryRes)
      setCategoryStats(categoryRes || [])

      // 获取优先级统计 - 添加时间范围参数
      console.log('Fetching priority stats...')
      const priorityRes = await statisticsApi.getPriorityStats({
        start_date: dateRange[0].format('YYYY-MM-DD'),
        end_date: dateRange[1].format('YYYY-MM-DD'),
        task_type: taskType
      })
      console.log('Priority stats response:', priorityRes)
      setPriorityStats(priorityRes || [])
    } catch (error) {
      console.error('获取统计数据失败:', error)
      message.error(`获取统计数据失败: ${error.message || '未知错误'}`)
    } finally {
      setLoading(false)
    }
  }

  const handleDateRangeChange = (dates: [Dayjs | null, Dayjs | null]) => {
    if (dates && dates[0] && dates[1]) {
      setDateRange([dates[0], dates[1]])
    }
  }

  return (
    <div>
      <div style={{ marginBottom: 24 }}>
        <h2>数据统计</h2>

        <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
          <Col>
            <Radio.Group value={taskType} onChange={(e) => setTaskType(e.target.value)}>
              <Radio.Button value="parent">父任务</Radio.Button>
              <Radio.Button value="child">子任务</Radio.Button>
            </Radio.Group>
          </Col>
          <Col>
            <Radio.Group value={dimension} onChange={(e) => setDimension(e.target.value)}>
              <Radio.Button value="week">周</Radio.Button>
              <Radio.Button value="month">月</Radio.Button>
              <Radio.Button value="year">年</Radio.Button>
            </Radio.Group>
          </Col>
          <Col>
            <RangePicker
              value={dateRange}
              onChange={handleDateRangeChange}
              format="YYYY-MM-DD"
            />
          </Col>
        </Row>
      </div>

      <Spin spinning={loading}>
        {/* 概览统计卡片 */}
        <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
          <Col xs={24} sm={12} md={8} lg={6} xl={4}>
            <Card>
              <Statistic
                title="任务总数"
                value={overviewStats.totalTasks}
                valueStyle={{ color: '#1890ff' }}
              />
            </Card>
          </Col>
          <Col xs={24} sm={12} md={8} lg={6} xl={4}>
            <Card>
              <Statistic
                title="已完成"
                value={overviewStats.completedTasks}
                valueStyle={{ color: '#52c41a' }}
              />
            </Card>
          </Col>
          <Col xs={24} sm={12} md={8} lg={6} xl={4}>
            <Card>
              <Statistic
                title="进行中"
                value={overviewStats.inProgressTasks}
                valueStyle={{ color: '#fa8c16' }}
              />
            </Card>
          </Col>
          <Col xs={24} sm={12} md={8} lg={6} xl={4}>
            <Card>
              <Statistic
                title="失败"
                value={overviewStats.failedTasks}
                valueStyle={{ color: '#ff4d4f' }}
              />
            </Card>
          </Col>
          <Col xs={24} sm={12} md={8} lg={6} xl={4}>
            <Card>
              <Statistic
                title="作废"
                value={overviewStats.cancelledTasks}
                valueStyle={{ color: '#d9d9d9' }}
              />
            </Card>
          </Col>
          <Col xs={24} sm={12} md={8} lg={6} xl={4}>
            <Card>
              <Statistic
                title="完成率"
                value={overviewStats.completionRate}
                suffix="%"
                valueStyle={{
                  color: overviewStats.completionRate >= 70 ? '#52c41a' :
                         overviewStats.completionRate >= 50 ? '#fa8c16' : '#ff4d4f'
                }}
              />
            </Card>
          </Col>
        </Row>

        {/* 每日趋势折线图 */}
        <Card
          title="每日任务趋势"
          style={{ marginBottom: 24 }}
        >
          {dailyStats.length > 0 ? (
            <Line
              data={dailyStats}
              xField="date"
              yField={['completed', 'failed', 'cancelled', 'started']}
              series={[
                {
                  name: '完成数',
                  color: '#52c41a',
                  smooth: true
                },
                {
                  name: '失败数',
                  color: '#ff4d4f',
                  smooth: true
                },
                {
                  name: '作废数',
                  color: '#d9d9d9',
                  smooth: true
                },
                {
                  name: '开始数',
                  color: '#1890ff',
                  smooth: true
                }
              ]}
              padding="auto"
              height={300}
              xAxis={{
                tickCount: 10,
                label: {
                  autoHide: true,
                  autoRotate: true
                }
              }}
              yAxis={{
                label: {
                  formatter: (v) => `${v}`
                }
              }}
              legend={{
                position: 'top'
              }}
              tooltip={{
                enterable: true,
                domStyles: {
                  'g2-tooltip': {
                    boxShadow: '0px 0px 8px rgba(0, 0, 0, 0.15)',
                    borderRadius: '8px',
                    padding: '12px',
                  }
                }
              }}
            />
          ) : <Empty description="暂无数据" />}
        </Card>

        {/* 月度统计柱状图 */}
        <Card
          title="月度任务统计"
          style={{ marginBottom: 24 }}
        >
          {monthlyStats.length > 0 ? (
            <Column
              data={monthlyStats}
              xField="month"
              yField={['total', 'completed', 'failed', 'cancelled', 'started']}
              series={[
                {
                  name: '总数',
                  color: '#1890ff'
                },
                {
                  name: '完成',
                  color: '#52c41a'
                },
                {
                  name: '失败',
                  color: '#ff4d4f'
                },
                {
                  name: '作废',
                  color: '#d9d9d9'
                },
                {
                  name: '开始',
                  color: '#fa8c16'
                }
              ]}
              height={300}
              label={{
                position: 'middle'
              }}
              legend={{
                position: 'top'
              }}
              xAxis={{
                label: {
                  autoHide: true,
                  autoRotate: true
                }
              }}
              yAxis={{
                label: {
                  formatter: (v) => `${v}`
                }
              }}
              tooltip={{
                enterable: true
              }}
            />
          ) : <Empty description="暂无数据" />}
        </Card>

        {/* 分类统计 */}
        <Row gutter={[16, 16]}>
          <Col xs={24} lg={12}>
            <Card title="任务类别分布">
              {categoryStats.length > 0 ? (
                <Column
                  data={categoryStats}
                  xField="category"
                  yField="count"
                  height={250}
                  label={{
                    position: 'middle'
                  }}
                  color={['#1890ff', '#52c41a', '#fa8c16']}
                  meta={{
                    formatter: (datum) => ({
                      name: '任务数',
                      value: datum.count
                    })
                  }}
                  xAxis={{
                    label: {
                      autoRotate: true
                    }
                  }}
                />
              ) : <Empty description="暂无数据" />}
            </Card>
          </Col>
          <Col xs={24} lg={12}>
            <Card title="任务优先级分布">
              {priorityStats.length > 0 ? (
                <Column
                  data={priorityStats}
                  xField="priority"
                  yField="count"
                  height={250}
                  label={{
                    position: 'middle'
                  }}
                  color={['#ff4d4f', '#fa8c16', '#1890ff']}
                  xAxis={{
                    label: {
                      autoRotate: true
                    }
                  }}
                />
              ) : <Empty description="暂无数据" />}
            </Card>
          </Col>
        </Row>

        {/* 完成率趋势 */}
        <Card
          title="完成率趋势"
          style={{ marginBottom: 24 }}
        >
          {dailyStats.length > 0 ? (
            <Line
              data={dailyStats.map(item => ({
                ...item,
                completionRate: item.total > 0 ? Math.round((item.completed / item.total) * 100) : 0
              }))}
              xField="date"
              yField="completionRate"
              series={[
                {
                  name: '完成率',
                  color: '#52c41a',
                  smooth: true
                }
              ]}
              height={300}
              xAxis={{
                tickCount: 10
              }}
              yAxis={{
                min: 0,
                max: 100,
                label: {
                  formatter: (v) => `${v}%`
                }
              }}
              tooltip={{
                formatter: (datum) => ({
                  name: '完成率',
                  value: `${datum.completionRate}%`
                })
              }}
            />
          ) : <Empty description="暂无数据" />}
        </Card>
      </Spin>
    </div>
  )
}

export default Statistics
