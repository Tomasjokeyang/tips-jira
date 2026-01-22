# 📚 Tips-Jira 前端项目完全指南

## 🏗️ 一、整体架构（就像建房子）

把前端项目想象成一栋房子：
- **地基**：`index.html`（浏览器打开的第一个文件）
- **框架**：React（建房子的钢筋水泥）
- **装修**：Ant Design（现成的家具和装饰）
- **管道**：Vite（快速建房工具）

---

## 📁 二、文件结构详解

```
frontend/
├── index.html          # 🚪 入口页面（用户访问的第一个页面）
├── package.json        # 📦 项目配置（记录需要哪些工具和材料）
├── vite.config.ts      # ⚙️ 开发工具配置
├── src/                # 💻 源代码文件夹（所有代码都在这里）
│   ├── main.tsx        # 🎬 启动文件（程序从这里开始运行）
│   ├── App.tsx         # 🗺️ 路由配置（决定显示哪个页面）
│   ├── types/          # 📝 类型定义（定义数据的形状）
│   ├── api/            # 🌐 后端通信（和服务器交流）
│   ├── store/          # 🗄️ 状态管理（记住数据）
│   ├── components/     # 🧩 公共组件（可复用的积木）
│   └── pages/          # 📄 页面（用户看到的界面）
```

---

## 🔍 三、核心文件详解

### 1️⃣ **package.json** - 项目的"购物清单"

```json
{
  "dependencies": {
    "react": "^18.2.0",           // React框架（核心）
    "antd": "^5.12.8",            // Ant Design组件库（现成的按钮、表格等）
    "axios": "^1.6.5",            // HTTP请求工具（和后端通信）
    "react-router-dom": "^6.21.1", // 页面路由（页面跳转）
    "zustand": "^4.4.7"           // 状态管理（记住数据）
  }
}
```

**类比**：这就像装修房子的购物清单
- `react`：钢筋水泥（基础框架）
- `antd`：宜家家具（现成的UI组件）
- `axios`：快递员（负责收发数据）
- `zustand`：记事本（记住应用的状态）

---

### 2️⃣ **index.html** - 浏览器打开的第一个页面

```html
<body>
  <div id="root"></div>               <!-- React挂载的地方 -->
  <script src="/src/main.tsx"></script> <!-- 加载主程序 -->
</body>
```

**作用**：提供一个空盒子（`id="root"`），React会把所有内容填进去

---

### 3️⃣ **main.tsx** - 程序启动文件

```tsx
ReactDOM.createRoot(document.getElementById('root')!).render(
  <ConfigProvider locale={zhCN}>  {/* 配置中文 */}
    <App />                         {/* 加载主应用 */}
  </ConfigProvider>
)
```

**作用**：
1. 找到 `index.html` 中的 `root` 元素
2. 把 React 应用塞进去
3. 设置中文语言

---

### 4️⃣ **App.tsx** - 路由配置（交通指挥）

```tsx
<BrowserRouter>
  <Routes>
    <Route path="/" element={<Layout />}>           {/* 布局框架 */}
      <Route path="tasks" element={<TaskList />} /> {/* /tasks → 任务列表 */}
      <Route path="board" element={<TaskBoard />} />{/* /board → 看板 */}
      <Route path="statistics" element={<Statistics />} />
    </Route>
  </Routes>
</BrowserRouter>
```

**类比**：就像导航系统
- 用户访问 `/tasks` → 显示任务列表页面
- 用户访问 `/board` → 显示看板页面
- 用户访问 `/statistics` → 显示统计页面

---

### 5️⃣ **types/task.ts** - 数据类型定义（设计图纸）

```typescript
export interface Task {
  id?: number            // 任务ID（可选）
  title: string          // 标题（必填）
  description?: string   // 描述（可选）
  category: TaskCategory // 类别：work|study|exercise
  status: TaskStatus     // 状态：todo|in_progress|done
  priority: TaskPriority // 优先级：low|medium|high
}
```

**作用**：
- 定义"任务"长什么样
- TypeScript会检查你有没有填错字段
- **类比**：建筑图纸，规定房子必须有几个房间

---

### 6️⃣ **api/axios.ts** - HTTP客户端配置（快递站）

```typescript
const apiClient = axios.create({
  baseURL: '/api/v1',    // 所有请求的前缀
  timeout: 10000,        // 10秒超时
})
```

**作用**：
- 统一配置所有 HTTP 请求
- 设置超时时间（防止一直等待）
- 自动添加请求头

---

### 7️⃣ **api/task.ts** - 任务API封装（快递员手册）

```typescript
export const taskApi = {
  getTasks: () => apiClient.get('/tasks'),        // 获取任务列表
  createTask: (data) => apiClient.post('/tasks', data), // 创建任务
  updateTask: (id, data) => apiClient.put(`/tasks/${id}`, data), // 更新
  deleteTask: (id) => apiClient.delete(`/tasks/${id}`), // 删除
}
```

**作用**：
- 封装所有和后端通信的方法
- 调用 `taskApi.getTasks()` 就能获取任务列表
- **类比**：快递员的送货手册

---

### 8️⃣ **store/taskStore.ts** - 状态管理（记事本）

```typescript
export const useTaskStore = create((set) => ({
  tasks: [],              // 当前任务列表
  loading: false,         // 是否正在加载
  
  fetchTasks: async () => {  // 获取任务
    const tasks = await taskApi.getTasks()
    set({ tasks })        // 更新状态
  },
  
  addTask: async (task) => { // 添加任务
    await taskApi.createTask(task)
    // 重新获取列表
  }
}))
```

**作用**：
- **全局数据存储**：所有页面共享同一份数据
- 自动更新界面：数据变化时，页面自动刷新
- **类比**：一个所有人共用的记事本，任何人修改后其他人都能看到

**使用方法**：
```tsx
const { tasks, fetchTasks } = useTaskStore() // 读取数据
fetchTasks() // 调用方法
```

---

### 9️⃣ **components/Layout.tsx** - 页面布局（房子框架）

```tsx
<Layout>
  <Header>              {/* 顶部导航栏 */}
    <div>Tips Jira</div>
    <Menu items={menuItems} /> {/* 菜单 */}
  </Header>
  <Content>             {/* 主内容区域 */}
    <Outlet />          {/* 子页面显示在这里 */}
  </Content>
</Layout>
```

**作用**：
- 提供统一的页面框架（顶部菜单 + 主内容）
- `<Outlet />` 会根据路由显示不同的页面
- **类比**：房子的框架，不同房间在里面切换

---

### 🔟 **pages/TaskList.tsx** - 任务列表页面

```tsx
const TaskList = () => {
  // 1. 从 store 获取数据和方法
  const { tasks, loading, fetchTasks, addTask, deleteTask } = useTaskStore()
  
  // 2. 页面加载时获取任务列表
  useEffect(() => {
    fetchTasks()
  }, [])
  
  // 3. 渲染界面
  return (
    <div>
      <Button onClick={() => setModalVisible(true)}>新建任务</Button>
      <Table dataSource={tasks} columns={columns} />  {/* 表格 */}
      <Modal visible={modalVisible}>                   {/* 弹窗 */}
        <Form>...</Form>
      </Modal>
    </div>
  )
}
```

**流程**：
1. 页面加载 → 调用 `fetchTasks()` 获取数据
2. 点击"新建" → 打开弹窗
3. 填写表单 → 调用 `addTask()` 创建任务
4. 点击"删除" → 调用 `deleteTask()` 删除任务

---

## 🔄 四、数据流转流程（完整链路）

### 场景：用户创建一个任务

```
1. 用户点击"新建任务"按钮
   ↓
2. 打开 Modal 弹窗，显示表单
   ↓
3. 用户填写：标题、类别、优先级
   ↓
4. 点击"确定" → 调用 handleAdd()
   ↓
5. handleAdd() 调用 store 的 addTask()
   ↓
6. addTask() 调用 taskApi.createTask()
   ↓
7. axios 发送 POST 请求到后端 /api/v1/tasks
   ↓
8. 后端处理后返回新任务
   ↓
9. store 重新调用 fetchTasks() 获取最新列表
   ↓
10. tasks 状态更新 → Table 组件自动刷新
```

---

## 🛠️ 五、如何修改和维护

### 📝 **场景1：添加一个新字段（如"截止日期"）**

**步骤**：

1. **修改类型定义** (`types/task.ts`)
```typescript
export interface Task {
  // ... 其他字段
  due_date?: string  // ✅ 添加这行
}
```

2. **修改表单** (`pages/TaskList.tsx`)
```tsx
<Form.Item name="due_date" label="截止日期">
  <Input type="date" />  {/* ✅ 添加日期输入框 */}
</Form.Item>
```

3. **修改表格列** (`pages/TaskList.tsx`)
```tsx
const columns = [
  // ... 其他列
  { title: '截止日期', dataIndex: 'due_date', key: 'due_date' } // ✅ 添加列
]
```

---

### 📝 **场景2：修改页面样式**

```tsx
// 修改按钮颜色
<Button type="primary" danger>  {/* danger 变成红色 */}

// 修改表格间距
<Table style={{ marginTop: 20 }} />  {/* 添加上边距 */}

// 修改字体大小
<div style={{ fontSize: '18px' }}>标题</div>
```

---

### 📝 **场景3：添加一个新页面**

**步骤**：

1. **创建页面文件** (`src/pages/MyNewPage.tsx`)
```tsx
const MyNewPage = () => {
  return <div>我的新页面</div>
}
export default MyNewPage
```

2. **添加路由** (`App.tsx`)
```tsx
<Route path="mypage" element={<MyNewPage />} />
```

3. **添加菜单** (`components/Layout.tsx`)
```tsx
const menuItems = [
  // ...
  { key: '/mypage', label: '我的页面' } // ✅ 添加这行
]
```

---

## 🎯 六、常用组件使用（Ant Design）

### 按钮
```tsx
<Button type="primary">主要按钮</Button>
<Button type="default">默认按钮</Button>
<Button danger>危险按钮</Button>
```

### 表格
```tsx
<Table 
  dataSource={tasks}      // 数据
  columns={columns}       // 列定义
  loading={loading}       // 加载状态
  rowKey="id"            // 唯一标识
/>
```

### 表单
```tsx
<Form form={form} onFinish={handleSubmit}>
  <Form.Item name="title" label="标题" rules={[{ required: true }]}>
    <Input />
  </Form.Item>
</Form>
```

### 弹窗
```tsx
<Modal 
  open={visible}           // 是否显示
  onOk={handleOk}         // 确定按钮
  onCancel={handleCancel} // 取消按钮
>
  内容
</Modal>
```

### 消息提示
```tsx
message.success('成功！')
message.error('失败！')
message.warning('警告！')
```

---

## 🚀 七、启动和调试

### 启动项目
```bash
bash start-frontend.sh
```

### 访问地址
```
http://localhost:5173
```

### 调试技巧

1. **查看控制台**：浏览器按 `F12` → Console 标签
2. **查看网络请求**：F12 → Network 标签
3. **修改代码后自动刷新**：Vite 支持热更新
4. **打印调试信息**：
```tsx
console.log('当前任务列表：', tasks)
```

---

## 📖 八、推荐学习资源

1. **React 官方文档**：https://react.dev/learn
2. **Ant Design 组件库**：https://ant.design/components/overview-cn
3. **TypeScript 手册**：https://www.typescriptlang.org/docs/
4. **Zustand 文档**：https://docs.pmnd.rs/zustand/

---

## ✅ 总结

| 文件/文件夹 | 作用 | 修改频率 |
|------------|------|---------|
| `pages/` | 页面界面 | ⭐⭐⭐ 经常 |
| `types/` | 数据结构定义 | ⭐⭐ 偶尔 |
| `api/` | 后端接口调用 | ⭐⭐ 偶尔 |
| `store/` | 状态管理 | ⭐⭐ 偶尔 |
| `components/` | 公共组件 | ⭐ 很少 |
| `App.tsx` | 路由配置 | ⭐ 很少 |

**核心理念**：
- **组件化**：把界面拆成小块（按钮、表格、表单）
- **状态驱动**：数据变化 → 界面自动更新
- **单向数据流**：用户操作 → 修改状态 → 更新界面

现在您可以尝试启动前端了！如果遇到问题随时问我 😊