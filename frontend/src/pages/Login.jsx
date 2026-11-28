import { useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { login, simpanSesi } from '../api/auth'
import { uraikanGalat } from '../api/galat'

export default function Login() {
  const navigasi = useNavigate()
  const lokasi = useLocation()
  const [form, setForm] = useState({ email: '', kata_sandi: '' })
  const [galat, setGalat] = useState('')
  const [galatForm, setGalatForm] = useState({})
  const [mengirim, setMengirim] = useState(false)

  function ubahField(e) {
    const { name, value } = e.target
    setForm((f) => ({ ...f, [name]: value }))
  }

  async function kirim(e) {
    e.preventDefault()
    setMengirim(true)
    setGalat('')
    setGalatForm({})
    try {
      const res = await login(form)
      simpanSesi(res.data)
      navigasi('/alat-musik')
    } catch (err) {
      const u = uraikanGalat(err)
      setGalat(u.pesan)
      setGalatForm(u.field)
    } finally {
      setMengirim(false)
    }
  }

  return (
    <section style={{ maxWidth: 400, margin: '0 auto' }}>
      <h2>Masuk</h2>
      {lokasi.state?.pesan && <p className="info sukses">{lokasi.state.pesan}</p>}
      {galat && <p className="info galat">{galat}</p>}

      <form className="kartu" onSubmit={kirim} noValidate>
        <label>Email
          <input name="email" type="email" value={form.email} onChange={ubahField} />
          {galatForm.email && <small>{galatForm.email}</small>}
        </label>
        <label>Kata sandi
          <input name="kata_sandi" type="password" value={form.kata_sandi} onChange={ubahField} />
          {galatForm.kata_sandi && <small>{galatForm.kata_sandi}</small>}
        </label>
        <button type="submit" disabled={mengirim}>{mengirim ? 'Memproses...' : 'Masuk'}</button>
      </form>

      <p>Belum punya akun? <Link to="/registrasi">Daftar</Link></p>
    </section>
  )
}