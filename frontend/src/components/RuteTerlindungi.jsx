import { Navigate, Outlet } from 'react-router-dom'
import { adaSesi, adalahAdmin } from '../api/auth'

// Dipakai sebagai "layout route": halaman di dalamnya hanya bisa dibuka setelah login.
// hanyaAdmin menambah syarat peran admin.
export default function RuteTerlindungi({ hanyaAdmin = false }) {
  if (!adaSesi()) {
    return <Navigate to="/login" replace />
  }
  if (hanyaAdmin && !adalahAdmin()) {
    return <Navigate to="/" replace />
  }
  return <Outlet />
}