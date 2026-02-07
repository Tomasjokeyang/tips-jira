import { useState } from 'react'
import { Form, Input, Button, Card, message, Tabs, Row, Col } from 'antd'
import { UserOutlined, LockOutlined, MailOutlined, SafetyOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'
import { useUserStore } from '../store/userStore'
import { authApi } from '../api/auth'

const Login = () => {
  const navigate = useNavigate()
  const { login } = useUserStore()
  const [loading, setLoading] = useState(false)
  const [codeCountdown, setCodeCountdown] = useState(0)
  const [codeTimer, setCodeTimer] = useState<ReturnType<typeof setInterval> | null>(null)

  // 用户名登录
  const handleLogin = async (values: any) => {
    setLoading(true)
    try {
      await login(values)
      message.success('登录成功')
      navigate('/')
    } catch (error: any) {
      message.error(error.response?.data?.error || '登录失败')
    } finally {
      setLoading(false)
    }
  }

  // 发送验证码
  const handleSendCode = async (type: 'register' | 'login', email: string) => {
    if (!email) {
      message.warning('请先输入邮箱地址')
      return
    }
    try {
      await authApi.sendCode({ email, type })
      message.success('验证码已发送，请查收邮件')

      setCodeCountdown(60)
      if (codeTimer) clearTimeout(codeTimer)

      const timer = setInterval(() => {
        setCodeCountdown((prev) => {
          if (prev <= 1) {
            clearInterval(timer)
            return 0
          }
          return prev - 1
        })
      }, 1000)
      setCodeTimer(timer)
    } catch (error: any) {
      message.error(error.response?.data?.error || '发送验证码失败')
    }
  }

  // 邮箱验证码登录
  const handleLoginWithCode = async (values: any) => {
    setLoading(true)
    try {
      const { email, code } = values
      await authApi.loginWithCode({ email, code })
      message.success('登录成功')
      navigate('/')
    } catch (error: any) {
      message.error(error.response?.data?.error || '登录失败')
    } finally {
      setLoading(false)
    }
  }

  // 邮箱验证码注册
  const handleRegisterWithCode = async (values: any) => {
    setLoading(true)
    try {
      const { username, email, code, password, nickname } = values
      await authApi.registerWithCode({ username, email, code, password, nickname })
      message.success('注册成功，请登录')
    } catch (error: any) {
      message.error(error.response?.data?.error || '注册失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={{
      display: 'flex',
      justifyContent: 'center',
      alignItems: 'center',
      minHeight: '100vh',
      background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)'
    }}>
      <Card
        style={{
          width: 480,
          borderRadius: 16,
          boxShadow: '0 20px 60px rgba(0, 0, 0, 0.3)'
        }}
      >
        <div style={{ textAlign: 'center', marginBottom: 32 }}>
          <h1 style={{ 
            fontSize: 36, 
            fontWeight: 700, 
            margin: 0,
            background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
            WebkitBackgroundClip: 'text',
            WebkitTextFillColor: 'transparent'
          }}>
            Tips Jira
          </h1>
          <p style={{ 
            color: '#8c8c8c', 
            marginTop: 12, 
            fontSize: 16 
          }}>
            高效的个人任务管理平台
          </p>
        </div>

        <Tabs
          centered
          size="large"
          items={[
            {
              key: 'login',
              label: <span style={{ fontSize: 16, fontWeight: 500 }}>登录</span>,
              children: (
                <Tabs
                  type="card"
                  size="small"
                  items={[
                    {
                      key: 'username-login',
                      label: '用户名登录',
                      children: (
                        <Form onFinish={handleLogin} layout="vertical">
                          <Form.Item
                            label="用户名"
                            name="username"
                            rules={[{ required: true, message: '请输入用户名' }]}
                          >
                            <Input
                              prefix={<UserOutlined style={{ color: '#8c8c8c' }} />}
                              placeholder="请输入用户名"
                              size="large"
                            />
                          </Form.Item>

                          <Form.Item
                            label="密码"
                            name="password"
                            rules={[{ required: true, message: '请输入密码' }]}
                          >
                            <Input.Password
                              prefix={<LockOutlined style={{ color: '#8c8c8c' }} />}
                              placeholder="请输入密码"
                              size="large"
                            />
                          </Form.Item>

                          <Form.Item style={{ marginBottom: 0 }}>
                            <Button
                              type="primary"
                              htmlType="submit"
                              block
                              size="large"
                              loading={loading}
                              style={{ 
                                height: 44,
                                borderRadius: 8,
                                fontWeight: 500
                              }}
                            >
                              立即登录
                            </Button>
                          </Form.Item>
                        </Form>
                      )
                    },
                    {
                      key: 'email-login',
                      label: '邮箱登录',
                      children: (
                        <Form onFinish={handleLoginWithCode} layout="vertical">
                          <Form.Item
                            label="邮箱"
                            name="email"
                            rules={[{ required: true, message: '请输入邮箱' }, { type: 'email', message: '请输入有效的邮箱地址' }]}
                          >
                            <Input
                              prefix={<MailOutlined style={{ color: '#8c8c8c' }} />}
                              placeholder="请输入邮箱"
                              size="large"
                            />
                          </Form.Item>

                          <Form.Item
                            label="验证码"
                            name="code"
                            rules={[{ required: true, message: '请输入验证码' }]}
                          >
                            <Row gutter={12}>
                              <Col flex="1">
                                <Input
                                  prefix={<SafetyOutlined style={{ color: '#8c8c8c' }} />}
                                  placeholder="请输入验证码"
                                  size="large"
                                />
                              </Col>
                              <Col>
                                <Button
                                  size="large"
                                  disabled={codeCountdown > 0}
                                  onClick={(e) => {
                                    e.preventDefault()
                                    const emailInput = document.querySelector('input[name="email"]') as HTMLInputElement
                                    handleSendCode('login', emailInput?.value || '')
                                  }}
                                  style={{ width: 120, borderRadius: 8 }}
                                >
                                  {codeCountdown > 0 ? `${codeCountdown}s` : '获取验证码'}
                                </Button>
                              </Col>
                            </Row>
                          </Form.Item>

                          <Form.Item style={{ marginBottom: 0 }}>
                            <Button
                              type="primary"
                              htmlType="submit"
                              block
                              size="large"
                              loading={loading}
                              style={{ 
                                height: 44,
                                borderRadius: 8,
                                fontWeight: 500
                              }}
                            >
                              立即登录
                            </Button>
                          </Form.Item>
                        </Form>
                      )
                    }
                  ]}
                />
              ),
            },
            {
              key: 'register',
              label: <span style={{ fontSize: 16, fontWeight: 500 }}>注册</span>,
              children: (
                <Form onFinish={handleRegisterWithCode} layout="vertical">
                  <Form.Item
                    label="用户名"
                    name="username"
                    rules={[
                      { required: true, message: '请输入用户名' },
                      { min: 3, max: 20, message: '用户名长度3-20字符' }
                    ]}
                  >
                    <Input
                      prefix={<UserOutlined style={{ color: '#8c8c8c' }} />}
                      placeholder="请输入用户名"
                      size="large"
                    />
                  </Form.Item>

                  <Form.Item
                    label="邮箱"
                    name="email"
                    rules={[
                      { required: true, message: '请输入邮箱' },
                      { type: 'email', message: '请输入有效的邮箱地址' }
                    ]}
                  >
                    <Input
                      prefix={<MailOutlined style={{ color: '#8c8c8c' }} />}
                      placeholder="请输入邮箱"
                      size="large"
                    />
                  </Form.Item>

                  <Form.Item
                    label="验证码"
                    name="code"
                    rules={[{ required: true, message: '请输入验证码' }]}
                  >
                    <Row gutter={12}>
                      <Col flex="1">
                        <Input
                          prefix={<SafetyOutlined style={{ color: '#8c8c8c' }} />}
                          placeholder="请输入邮箱验证码"
                          size="large"
                        />
                      </Col>
                      <Col>
                        <Button
                          size="large"
                          disabled={codeCountdown > 0}
                          onClick={(e) => {
                            e.preventDefault()
                            const emailInput = document.querySelector('input[name="email"]') as HTMLInputElement
                            handleSendCode('register', emailInput?.value || '')
                          }}
                          style={{ width: 120, borderRadius: 8 }}
                        >
                          {codeCountdown > 0 ? `${codeCountdown}s` : '获取验证码'}
                        </Button>
                      </Col>
                    </Row>
                  </Form.Item>

                  <Form.Item
                    label="密码"
                    name="password"
                    rules={[
                      { required: true, message: '请输入密码' },
                      { min: 6, message: '密码至少6位' }
                    ]}
                  >
                    <Input.Password
                      prefix={<LockOutlined style={{ color: '#8c8c8c' }} />}
                      placeholder="请设置密码"
                      size="large"
                    />
                  </Form.Item>

                  <Form.Item
                    label="昵称"
                    name="nickname"
                  >
                    <Input
                      placeholder="请输入昵称（可选）"
                      size="large"
                    />
                  </Form.Item>

                  <Form.Item style={{ marginBottom: 0 }}>
                    <Button
                      type="primary"
                      htmlType="submit"
                      block
                      size="large"
                      loading={loading}
                      style={{ 
                        height: 44,
                        borderRadius: 8,
                        fontWeight: 500
                      }}
                    >
                      注册账号
                    </Button>
                  </Form.Item>
                </Form>
              ),
            },
          ]}
        />
      </Card>
    </div>
  )
}

export default Login
