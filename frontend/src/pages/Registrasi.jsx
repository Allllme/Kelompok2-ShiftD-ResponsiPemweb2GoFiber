import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { registrasi } from '../api/auth'
import { uraikanGalat } from '../api/galat'

export default function Registrasi() {
  const navigasi = useNavigate()
  const [form, setForm] = useState({ nama: '', email: '', kata_sandi: '' })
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
      await registrasi(form)
      navigasi('/login', { state: { pesan: 'Registrasi berhasil, silakan masuk.' } })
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
      <h2>Registrasi</h2>
      {galat && <p className="info galat">{galat}</p>}

      <form className="kartu" onSubmit={kirim} noValidate>
        <label>Nama
          <input name="nama" value={form.nama} onChange={ubahField} />
          {galatForm.nama && <small>{galatForm.nama}</small>}
        </label>
        <label>Email
          <input name="email" type="email" value={form.email} onChange={ubahField} />
          {galatForm.email && <small>{galatForm.email}</small>}
        </label>
        <label>Kata sandi (minimal 8 karakter)
          <input name="kata_sandi" type="password" value={form.kata_sandi} onChange={ubahField} />
          {galatForm.kata_sandi && <small>{galatForm.kata_sandi}</small>}
        </label>
        <button type="submit" disabled={mengirim}>{mengirim ? 'Memproses...' : 'Daftar'}</button>
      </form>

      <p>Sudah punya akun? <Link to="/login">Masuk</Link></p>
    </section>
  )
}