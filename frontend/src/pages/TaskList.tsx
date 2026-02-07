import { useEffect, useState } from 'react'
import { Button, Table, Tag, Space, message, Modal, Form, Input, Select, Radio, Descriptions, Progress, Spin } from 'antd'
import { useTaskStore } from '../store/taskStore'
import { Task } from '../types/task'
import { taskApi } from '../api/task'

const TaskList = () => {
  const { tasks, loading, fetchTasks, addTask, deleteTask, updateTask } = useTaskStore()
  const [modalVisible, setModalVisible] = useState(false)
  const [isCycleTask, setIsCycleTask] = useState(false)
  const [detailModalVisible, setDetailModalVisible] = useState(false)
  const [childTasksModalVisible, setChildTasksModalVisible] = useState(false)
  const [selectedTask, setSelectedTask] = useState<Task | null>(null)
  const [childTasks, setChildTasks] = useState<any[]>([])
  const [loadingChildTasks, setLoadingChildTasks] = useState(false)
  const [form] = Form.useForm()

  useEffect(() => {
    fetchTasks()
    // 页面加载时自动更新过期任务
    taskApi.updateExpiredTasks().catch(err => {
      console.error('更新过期任务失败:', err)
    })
  }, [])

  const handleAdd = async () => {
    try {
      const values = await form.validateFields()

      // 周期任务必须有截止日期，且截止日期必须在创建时间之后
      if (isCycleTask) {
        if (!values.due_date) {
          message.error('周期任务必须设置截止日期')
          return
        }
        const dueDate = new Date(values.due_date)
        const now = new Date()
        if (dueDate <= now) {
          message.error('截止日期必须在当前时间之后')
          return
        }
      }

      // 添加默认状态，处理日期格式
      const taskData = {
        ...values,
        status: 'todo', // 默认状态
        is_cycle_task: isCycleTask, // 映射周期任务字段
        due_date: values.due_date ? `${values.due_date}T00:00:00Z` : undefined, // 转换为 ISO 格式
      }
      await addTask(taskData)
      message.success('创建成功')
      setModalVisible(false)
      form.resetFields()
      setIsCycleTask(false)
    } catch (error) {
      console.error('创建任务失败:', error)
      message.error('创建失败')
    }
  }

  const handleDelete = async (id: number) => {
    try {
      await deleteTask(id)
      message.success('删除成功')
    } catch (error) {
      message.error('删除失败')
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

  const handleCancelTask = async (id: number) => {
    try {
      await taskApi.updateTaskStatus(id, 'cancelled')
      message.success('已作废')
      fetchTasks()
    } catch (error) {
      message.error('作废失败')
    }
  }

  const handleViewDetail = (task: Task) => {
    setSelectedTask(task)
    setDetailModalVisible(true)
  }

  const handleViewChildTasks = async (task: Task) => {
    if (!task.is_cycle_task) return

    setSelectedTask(task)
    setLoadingChildTasks(true)
    setChildTasksModalVisible(true)
    try {
      const res = await taskApi.getChildTasks(task.id!)
      setChildTasks(res)
    } catch (error) {
      message.error('获取子任务失败')
    } finally {
      setLoadingChildTasks(false)
    }
  }

  // 判断子任务是否已过期
  const isChildTaskExpired = (dateStr: string) => {
    if (!dateStr) return false
    const childDate = new Date(dateStr)
    const now = new Date()
    return childDate < now
  }

  const columns = [
    {
      title: '标题',
      dataIndex: 'title',
      key: 'title',
      render: (title: string, record: Task) => (
        <div>
          {title}
          {record.is_cycle_task && (
            <Tag color="purple" style={{ marginLeft: 8 }}>
              {record.cycle_time_type === 'daily' ? '每日' :
               record.cycle_time_type === 'weekly' ? '每周' : '每月'}
            </Tag>
          )}
        </div>
      )
    },
    { title: '类别', dataIndex: 'category', key: 'category',
      render: (cat: string) => {
        const colorMap: Record<string, string> = {
          work: 'blue',
          study: 'green',
          exercise: 'orange',
        }
        const labelMap: Record<string, string> = {
          work: '工作',
          study: '学习',
          exercise: '锻炼',
        }
        return <Tag color={colorMap[cat]}>{labelMap[cat]}</Tag>
      }
    },
    { title: '状态', dataIndex: 'status', key: 'status',
      render: (status: string, record: Task) => {
        const colorMap: Record<string, string> = {
          todo: 'default',
          in_progress: 'processing',
          done: 'success',
          cancelled: 'default',
        }
        let labelMap: Record<string, string> = {
          todo: '待办',
          in_progress: '进行中',
          done: '完成',
          cancelled: '已作废',
        }

        // 检查任务是否过期
        const now = new Date()
        const isExpired = record.due_date ? new Date(record.due_date) < now : false

        // 如果是 todo 状态,根据是否过期和 has_started 来区分
        if (status === 'todo') {
          if (isExpired) {
            // 已过期
            if (record.has_started) {
              labelMap['todo'] = '未完成'  // 曾经开始过但现在未完成
            } else {
              labelMap['todo'] = '未开始'  // 从未开始
            }
          } else {
            // 未过期且没有开始,显示为"待办"
            labelMap['todo'] = '待办'
          }
        }

        return <Tag color={colorMap[status]}>{labelMap[status]}</Tag>
      }
    },
    { title: '截止日期', dataIndex: 'due_date', key: 'due_date',
      render: (date: string) => date ? new Date(date).toLocaleDateString('zh-CN') : '-'
    },
    { title: '备注', dataIndex: 'description', key: 'description',
      render: (desc: string) => desc ? (desc.length > 20 ? desc.substring(0, 20) + '...' : desc) : '-'
    },
    {
      title: '进度',
      key: 'progress',
      width: 200,
      render: (_: any, record: Task) => {
        const isDone = record.status === 'done'
        // 判断任务是否已过期
        const isExpired = record.due_date && new Date(record.due_date) < new Date()
        const doneCount = record.is_cycle_task ? record.cycle_done || 0 : (isDone ? 1 : (isExpired ? 0 : 0))
        const failedCount = record.cycle_failed || 0
        const totalCount = record.is_cycle_task ? (record.cycle_total || 0) : 1
        // 进度计算：成功+失败都算作进度，过期未完成的也算进度（但作为失败）
        const completedCount = doneCount + failedCount + (record.is_cycle_task ? 0 : (isExpired && !isDone ? 1 : 0))
        const progressPercent = totalCount > 0 ? Math.round((completedCount / totalCount) * 100) : 0

        return (
          <div>
            <Progress
              percent={progressPercent}
              size="small"
              format={() => `${completedCount}/${totalCount || '∞'}`}
              status={isDone ? 'success' : (isExpired ? 'exception' : 'active')}
            />
            {record.is_cycle_task && (doneCount > 0 || failedCount > 0) && (
              <div style={{ fontSize: '12px', marginTop: '4px' }}>
                <span style={{ color: '#52c41a' }}>成功: {doneCount}</span>
                {failedCount > 0 && (
                  <span style={{ color: '#ff4d4f', marginLeft: '8px' }}>失败: {failedCount}</span>
                )}
              </div>
            )}
          </div>
        )
      }
    },
    { title: '优先级', dataIndex: 'priority', key: 'priority',
      render: (priority: string) => {
        const colorMap: Record<string, string> = {
          low: 'default',
          medium: 'warning',
          high: 'error',
        }
        const labelMap: Record<string, string> = {
          low: '低',
          medium: '中',
          high: '高',
        }
        return <Tag color={colorMap[priority]}>{labelMap[priority]}</Tag>
      }
    },
    { title: '操作', key: 'action',
      render: (_: any, record: Task) => (
        <Space>
          <Button type="default" onClick={() => handleViewDetail(record)}>详情</Button>
          {record.is_cycle_task && (
            <Button type="primary" onClick={() => handleViewChildTasks(record)}>子任务</Button>
          )}
          {record.status !== 'cancelled' && record.status !== 'done' && (
            <Button danger onClick={() => handleCancelTask(record.id!)}>作废</Button>
          )}
          <Button danger onClick={() => handleDelete(record.id!)}>删除</Button>
        </Space>
      )
    },
  ]

  return (
    <div>
      <div style={{ marginBottom: 16 }}>
        <Button type="primary" onClick={() => setModalVisible(true)}>新建任务</Button>
      </div>
      <Table columns={columns} dataSource={tasks} rowKey="id" loading={loading} />
      
      <Modal title="新建任务" open={modalVisible} onOk={handleAdd} onCancel={() => {
        setModalVisible(false)
        setIsCycleTask(false)
        form.resetFields()
      }}>
        <Form form={form} layout="vertical">
          <Form.Item name="title" label="标题" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="category" label="类别" rules={[{ required: true }]}>
            <Select>
              <Select.Option value="work">工作</Select.Option>
              <Select.Option value="study">学习</Select.Option>
              <Select.Option value="exercise">锻炼</Select.Option>
            </Select>
          </Form.Item>
          
          <Form.Item label="是否为周期任务">
            <Radio.Group 
              value={isCycleTask} 
              onChange={(e) => {
                setIsCycleTask(e.target.value)
                if (!e.target.value) {
                  form.setFieldValue('cycle_time_type', undefined)
                }
              }}
            >
              <Radio value={false}>否</Radio>
              <Radio value={true}>是</Radio>
            </Radio.Group>
          </Form.Item>
          
          {isCycleTask && (
            <Form.Item name="cycle_time_type" label="周期类型" rules={[{ required: isCycleTask }]}>
              <Select>
                <Select.Option value="daily">每日</Select.Option>
                <Select.Option value="weekly">每周</Select.Option>
                <Select.Option value="monthly">每月</Select.Option>
              </Select>
            </Form.Item>
          )}
          <Form.Item
            name="due_date"
            label="截止日期"
            rules={[{ required: isCycleTask, message: '周期任务必须设置截止日期' }]}
          >
            <Input type="date" />
          </Form.Item>
          <Form.Item name="priority" label="优先级" initialValue="medium">
            <Select>
              <Select.Option value="low">低</Select.Option>
              <Select.Option value="medium">中</Select.Option>
              <Select.Option value="high">高</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea />
          </Form.Item>
        </Form>
      </Modal>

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
                selectedTask.status === 'done' ? 'success' : 'default'
              }>
                {(() => {
                  let statusText = ''
                  if (selectedTask.status === 'todo') {
                    // 检查是否过期
                    const now = new Date()
                    const isExpired = selectedTask.due_date ? new Date(selectedTask.due_date) < now : false

                    if (isExpired) {
                      statusText = selectedTask.has_started ? '未完成' : '未开始'
                    } else {
                      statusText = '待办'
                    }
                  } else if (selectedTask.status === 'in_progress') {
                    statusText = '进行中'
                  } else if (selectedTask.status === 'done') {
                    statusText = '完成'
                  } else {
                    statusText = '已作废'
                  }
                  return statusText
                })()}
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
                   selectedTask.cycle_time_type === 'weekly' ? '每周' : '每月'}
                </Tag>
              </Descriptions.Item>
            )}
            {selectedTask.is_cycle_task && (
              <Descriptions.Item label="进度">
                <div>
                  <Progress
                    percent={(selectedTask.cycle_total || 0) > 0 ? Math.round((((selectedTask.cycle_done || 0) + (selectedTask.cycle_failed || 0)) / (selectedTask.cycle_total || 0)) * 100) : 0}
                    format={() => `${(selectedTask.cycle_done || 0) + (selectedTask.cycle_failed || 0)}/${selectedTask.cycle_total || '∞'}`}
                    size="small"
                    status={selectedTask.status === 'done' ? 'success' : 'active'}
                  />
                  {(selectedTask.cycle_done || 0) > 0 || (selectedTask.cycle_failed || 0) > 0 ? (
                    <div style={{ fontSize: '14px', marginTop: '8px' }}>
                      <span style={{ color: '#52c41a', fontWeight: 'bold' }}>成功: {selectedTask.cycle_done || 0}</span>
                      {(selectedTask.cycle_failed || 0) > 0 && (
                        <span style={{ color: '#ff4d4f', fontWeight: 'bold', marginLeft: '16px' }}>失败: {selectedTask.cycle_failed || 0}</span>
                      )}
                    </div>
                  ) : null}
                </div>
              </Descriptions.Item>
            )}
            <Descriptions.Item label="截止日期">
              {selectedTask.due_date ? new Date(selectedTask.due_date).toLocaleDateString('zh-CN') : '-'}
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

      {/* 子任务详情模态框 */}
      <Modal
        title={`子任务详情 - ${selectedTask?.title}`}
        open={childTasksModalVisible}
        onCancel={() => setChildTasksModalVisible(false)}
        footer={[
          <Button key="close" onClick={() => setChildTasksModalVisible(false)}>
            关闭
          </Button>
        ]}
        width={900}
      >
        {selectedTask && (
          <div>
            <p style={{ marginBottom: 16, color: '#666' }}>
              周期类型：{selectedTask.cycle_time_type === 'daily' ? '每日' :
                          selectedTask.cycle_time_type === 'weekly' ? '每周' :
                          selectedTask.cycle_time_type === 'monthly' ? '每月' : selectedTask.cycle_time_type}
            </p>
            <Table
              columns={[
                {
                  title: '日期',
                  dataIndex: 'date',
                  key: 'date',
                  render: (date: string) => new Date(date).toLocaleDateString('zh-CN'),
                },
                {
                  title: '开始时间',
                  dataIndex: 'started_at',
                  key: 'started_at',
                  render: (started_at: string) => started_at ? new Date(started_at).toLocaleString('zh-CN') : '-',
                },
                {
                  title: '完成时间',
                  dataIndex: 'completed_at',
                  key: 'completed_at',
                  render: (completed_at: string) => completed_at ? new Date(completed_at).toLocaleString('zh-CN') : '-',
                },
                {
                  title: '状态',
                  dataIndex: 'status',
                  key: 'status',
                  render: (status: string, record: any) => {
                    const isExpired = isChildTaskExpired(record.date)
                    if (status === 'done') {
                      return <Tag color="success">成功</Tag>
                    } else if (isExpired) {
                      return <Tag color="error">失败</Tag>
                    } else {
                      const colorMap: Record<string, string> = {
                        todo: 'default',
                        in_progress: 'processing',
                      }
                      return <Tag color={colorMap[status]}>
                        {status === 'todo' ? '待办' : '进行中'}
                      </Tag>
                    }
                  },
                },
              ]}
              dataSource={childTasks}
              rowKey="id"
              loading={loadingChildTasks}
              pagination={false}
              style={{ marginTop: 16 }}
            />
          </div>
        )}
      </Modal>
    </div>
  )
}

export default TaskList
