# 邮箱验证码功能

## 功能说明

已添加邮箱验证码功能，支持：
1. 注册时通过邮箱验证码注册
2. 登录时通过邮箱验证码登录
3. 验证码有效期：5分钟
4. 验证码限流：每1分钟只能发送一次

## 后端配置

在 `backend/.env` 文件中配置SMTP邮箱服务：

```env
# SMTP 邮件服务配置
SMTP_HOST=smtp.qq.com
SMTP_PORT=587
SMTP_USER=your_email@qq.com
SMTP_PASSWORD=your_smtp_password
SMTP_FROM=tips-jira <your_email@qq.com>
```

### QQ邮箱SMTP配置示例

1. 登录QQ邮箱 → 设置 → 账户 → POP3/IMAP/SMTP/Exchange/CardDAV/CalDAV服务
2. 开启IMAP/SMTP服务
3. 生成授权码（不是QQ密码）
4. 使用以下配置：
   - SMTP_HOST: smtp.qq.com
   - SMTP_PORT: 587
   - SMTP_USER: 你的QQ邮箱地址
   - SMTP_PASSWORD: 授权码
   - SMTP_FROM: tips-jira <你的QQ邮箱>

## API接口

### 1. 发送验证码
```
POST /api/v1/auth/send-code
Content-Type: application/json

{
  "email": "user@example.com",
  "type": "register"  // 或 "login"
}

响应:
{
  "message": "验证码已发送，请查收邮件"
}
```

### 2. 邮箱验证码注册
```
POST /api/v1/auth/register-with-code
Content-Type: application/json

{
  "username": "testuser",
  "email": "test@example.com",
  "code": "123456",
  "password": "password123",
  "nickname": "测试用户"
}

响应:
{
  "id": 1,
  "username": "testuser",
  "email": "test@example.com",
  ...
}
```

### 3. 邮箱验证码登录
```
POST /api/v1/auth/login-with-code
Content-Type: application/json

{
  "email": "test@example.com",
  "code": "123456"
}

响应:
{
  "token": "eyJhbGc...",
  "user": {
    "id": 1,
    "username": "testuser",
    ...
  }
}
```

## 前端使用

登录页面已更新为4个Tab：
1. **登录** - 使用用户名+密码登录
2. **邮箱验证码登录** - 使用邮箱+验证码登录
3. **注册** - 使用用户名+邮箱+密码注册
4. **邮箱验证码注册** - 使用用户名+邮箱+验证码+密码注册

### 发送验证码功能
- 点击"发送验证码"按钮发送6位数字验证码到邮箱
- 60秒倒计时后可以重新发送
- 验证码5分钟内有效
- 同一邮箱1分钟内只能发送一次

## 数据库

新增 `verification_codes` 表：

```sql
CREATE TABLE verification_codes (
  id INT AUTO_INCREMENT PRIMARY KEY,
  email VARCHAR(255) NOT NULL,
  code VARCHAR(10) NOT NULL,
  expires_at DATETIME NOT NULL,
  used BOOLEAN DEFAULT FALSE,
  type VARCHAR(20) NOT NULL,  -- 'register' or 'login'
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_email (email)
);
```

## 注意事项

1. **SMTP配置**：使用邮箱的SMTP授权码，不是邮箱密码
2. **QQ邮箱**：需要开启IMAP/SMTP服务并生成授权码
3. **Gmail**：需要开启两步验证并生成应用专用密码
4. **163邮箱**：需要开启SMTP服务并使用授权码

## 测试建议

1. 先在本地测试SMTP配置是否正确
2. 使用测试邮箱发送验证码
3. 检查垃圾邮件文件夹
4. 验证5分钟有效期
5. 测试1分钟限流功能
