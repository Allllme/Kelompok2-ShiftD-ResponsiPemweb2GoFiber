import { Link, useLocation, useNavigate } from 'react-router-dom'
import { adaSesi, adalahAdmin, ambilPengguna, hapusSesi, logout } from '../api/auth'

export default function Bar() {
  useLocation() // agar bar dirender ulang setiap pindah halaman (mis. setelah login)
  const navigasi = useNavigate()
  const masuk = adaSesi()
  const pengguna = ambilPengguna()

  async function keluar() {
    try {
      await logout()
    } catch {
      // tetap hapus sesi di sisi klien walau server tidak menjawab
    }
    hapusSesi()
    navigasi('/login')
  }

  return (
    <header className="bar">
      <strong>RuangBunyi</strong>
      <nav>
        {masuk && <Link to="/alat-musik">Alat Musik</Link>}
        {masuk && <Link to="/peminjaman">Peminjaman</Link>}
        {masuk && adalahAdmin() && <Link to="/anggota">Anggota</Link>}
      </nav>
      {masuk && (
        <span style={{ marginLeft: 'auto', display: 'flex', gap: 12, alignItems: 'center' }}>
          {pengguna?.nama} ({pengguna?.peran})
          <button className="sekunder" onClick={keluar}>Keluar</button>
        </span>
      )}
    </header>
  )
}