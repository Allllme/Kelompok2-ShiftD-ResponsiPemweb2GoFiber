import { BrowserRouter, Routes, Route, Navigate, Link } from 'react-router-dom'
import AlatMusik from './pages/AlatMusik'

export default function App() {
  return (
    <BrowserRouter>
      <header className="bar">
        <strong>RuangBunyi</strong>
        <nav>
          <Link to="/alat-musik">Alat Musik</Link>
        </nav>
      </header>
      <main className="isi">
        <Routes>
          <Route path="/" element={<Navigate to="/alat-musik" replace />} />
          <Route path="/alat-musik" element={<AlatMusik />} />
        </Routes>
      </main>
    </BrowserRouter>
  )
}
