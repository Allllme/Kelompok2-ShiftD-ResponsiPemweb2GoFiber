import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import Bar from './components/Bar'
import RuteTerlindungi from './components/RuteTerlindungi'
import Login from './pages/Login'
import Registrasi from './pages/Registrasi'
import AlatMusik from './pages/AlatMusik'
import Anggota from './pages/Anggota'
import Peminjaman from './pages/Peminjaman'

export default function App() {
  return (
    <BrowserRouter>
      <Bar />
      <main className="isi">
        <Routes>
          <Route path="/" element={<Navigate to="/alat-musik" replace />} />
          <Route path="/login" element={<Login />} />
          <Route path="/registrasi" element={<Registrasi />} />

          {/* Halaman yang butuh login. Alma dan Thufail menambah Route di dalam blok ini. */}
          <Route element={<RuteTerlindungi />}>
            <Route path="/alat-musik" element={<AlatMusik />} />
            <Route path="/peminjaman" element={<Peminjaman />} />
          </Route>

          {/* Halaman khusus admin */}
          <Route element={<RuteTerlindungi hanyaAdmin />}>
            <Route path="/anggota" element={<Anggota />} />
          </Route>

          <Route path="*" element={<p>Halaman tidak ditemukan</p>} />
        </Routes>
      </main>
    </BrowserRouter>
  )
}