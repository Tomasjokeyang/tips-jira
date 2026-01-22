import { useEffect, useState } from 'react'
import { Button, Table, Tag, Space, message, Modal, Form, Input, Select, Radio, Descriptions } from 'antd'
import { useTaskStore } from '../store/taskStore'
import { Task } from '../types/task'

const TaskList = () => {
  const { tasks, loading, fetchTasks, addTask, deleteTask, updateTask } = useTaskStore()
  const [modalVisible, setModalVisible] = useState(false)
  const [isCycleTask, setIsCycleTask] = useState(false)
  const [detailModalVisible, setDetailModalVisible] = useState(false)
  const [selectedTask, setSelectedTask] = useState<Task | null>(null)
  const [form] = Form.useForm()

  useEffect(() => {
    fetchTasks()
  }, [])

  const handleAdd = async () => {
    try {
      const values = await form.validateFields()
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

  const handleViewDetail = (task: Task) => {
    setSelectedTask(task)
    setDetailModalVisible(true)
  }

  const columns = [
    { 
      title: '标题', 
      dataIndex: 'title', 
      key: 'title',
      render: (title: string, record: Task) => (
        <span>
          {title}
          {record.is_cycle_task && (
            <Tag color="purple" style={{ marginLeft: 8 }}>
              {record.cycle_time_type === 'daily' ? '每日' : 
               record.cycle_time_type === 'weekly' ? '每周' : '每月'}
            </Tag>
          )}
        </span>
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
      render: (status: string) => {
        const colorMap: Record<string, string> = {
          todo: 'default',
          in_progress: 'processing',
          done: 'success',
        }
        const labelMap: Record<string, string> = {
          todo: '待办',
          in_progress: '进行中',
          done: '完成',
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
          {record.status === 'todo' && (
            <Button type="primary" onClick={() => handleStart(record.id!)}>开始执行</Button>
          )}
          {record.status === 'in_progress' && (
            <Button type="primary" onClick={() => handleComplete(record.id!)}>完成</Button>
          )}
          <Button type="default" onClick={() => handleViewDetail(record)}>详情</Button>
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
          <Form.Item name="due_date" label="截止日期">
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
                selectedTask.status === 'in_progress' ? 'processing' : 'success'
              }>
                {selectedTask.status === 'todo' ? '待办' :
                 selectedTask.status === 'in_progress' ? '进行中' : '完成'}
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
    </div>
  )
}

export default TaskList
