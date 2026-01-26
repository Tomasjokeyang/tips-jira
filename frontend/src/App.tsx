import { useEffect } from 'react'
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import Layout from './components/Layout'
import ProtectedRoute from './components/ProtectedRoute'
import Login from './pages/Login'
import Home from './pages/Home'
import TaskList from './pages/TaskList'
import TaskBoard from './pages/TaskBoard'
import Statistics from './pages/Statistics'
import { useUserStore } from './store/userStore'

function App() {
  const { loadUser } = useUserStore()

  useEffect(() => {
    loadUser() // 从 localStorage 加载用户信息
  }, [loadUser])

  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="/" element={
          <ProtectedRoute>
            <Layout />
          </ProtectedRoute>
        }>
          <Route index element={<Home />} />
          <Route path="tasks" element={<TaskList />} />
          <Route path="board" element={<TaskBoard />} />
          <Route path="statistics" element={<Statistics />} />
        </Route>
      </Routes>
    </BrowserRouter>
  )
}

export default App
