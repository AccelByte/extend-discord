import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import Connect from './pages/Connect'
import Login from './pages/Login'
import Register from './pages/Register'
import VerifyEmail from './pages/VerifyEmail'
import Success from './pages/Success'
import AlreadyLinked from './pages/AlreadyLinked'
import ErrorPage from './pages/Error'
import { getBasePath } from './lib/basePath'

function App() {
  return (
    <BrowserRouter basename={getBasePath()}>
      <Routes>
        <Route path="/connect" element={<Connect />} />
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
        <Route path="/verify-email" element={<VerifyEmail />} />
        <Route path="/success" element={<Success />} />
        <Route path="/already-linked" element={<AlreadyLinked />} />
        <Route path="/error" element={<ErrorPage />} />
        <Route path="/" element={<Navigate to="/connect" replace />} />
        <Route path="*" element={<Navigate to="/error?message=Page not found" replace />} />
      </Routes>
    </BrowserRouter>
  )
}

export default App
