import { useEffect, useState } from 'react'
import { daftarAnggota, simpanAnggota, hapusAnggota } from '../api/anggota'
import { uraikanGalat } from '../api/galat'

const KOSONG = { nama: '', email: '', telepon: '', posisi: '', status: 'aktif' }
const STATUS = [
  ['aktif', 'Aktif'],
  ['nonaktif', 'Nonaktif'],
]

export default function Anggota() {
  const [data, setData] = useState([])
  const [meta, setMeta] = useState(null)
  const [cariInput, setCariInput] = useState('')
  const [cari, setCari] = useState('')
  const [status, setStatus] = useState('')
  const [halaman, setHalaman] = useState(1)
  const [memuat, setMemuat] = useState(true)
  const [galat, setGalat] = useState('')
  const [sukses, setSukses] = useState('')
  const [form, setForm] = useState(null) // null = formulir tertutup
  const [galatForm, setGalatForm] = useState({})
  const [mengirim, setMengirim] = useState(false)
  const [idDihapus, setIdDihapus] = useState(null)
  const [muatUlang, setMuatUlang] = useState(0)

  // Tunda pencarian 400 ms agar tidak mengirim permintaan di setiap ketikan.
  useEffect(() => {
    const t = setTimeout(() => {
      setCari(cariInput)
      setHalaman(1)
    }, 400)
    return () => clearTimeout(t)
  }, [cariInput])

  // Ambil data setiap kali pencarian, filter, halaman, atau penanda muatUlang berubah.
  useEffect(() => {
    let dibatalkan = false
    setMemuat(true)
    daftarAnggota({ cari, status, halaman, per_halaman: 5 })
      .then((res) => {
        if (dibatalkan) return
        setData(Array.isArray(res.data) ? res.data : [])
        setMeta(res.meta)
        setGalat('')
      })
      .catch((err) => {
        if (!dibatalkan) setGalat(uraikanGalat(err).pesan)
      })
      .finally(() => {
        if (!dibatalkan) setMemuat(false)
      })
    return () => {
      dibatalkan = true
    }
  }, [cari, status, halaman, muatUlang])

  function bukaTambah() {
    setForm({ ...KOSONG })
    setGalatForm({})
    setGalat('')
    setSukses('')
  }

  function bukaUbah(a) {
    setForm({ ...a })
    setGalatForm({})
    setGalat('')
    setSukses('')
  }

  function ubahField(e) {
    const { name, value } = e.target
    setForm((f) => ({ ...f, [name]: value }))
  }

  async function kirim(e) {
    e.preventDefault()
    setMengirim(true)
    setGalatForm({})
    setGalat('')
    try {
      await simpanAnggota(form.id, {
        nama: form.nama,
        email: form.email,
        telepon: form.telepon,
        posisi: form.posisi,
        status: form.status,
      })
      setSukses(form.id ? 'Anggota berhasil diubah' : 'Anggota berhasil ditambahkan')
      setForm(null)
      setMuatUlang((n) => n + 1)
    } catch (err) {
      const u = uraikanGalat(err)
      setGalatForm(u.field)
      setGalat(u.pesan)
    } finally {
      setMengirim(false)
    }
  }

  async function hapus(a) {
    if (!window.confirm(`Hapus anggota "${a.nama}"? Akun login anggota ini juga ikut terhapus.`)) return
    setIdDihapus(a.id)
    setGalat('')
    setSukses('')
    try {
      await hapusAnggota(a.id)
      setSukses('Anggota berhasil dihapus')
      if (data.length === 1 && halaman > 1) setHalaman((h) => h - 1)
      else setMuatUlang((n) => n + 1)
    } catch (err) {
      setGalat(uraikanGalat(err).pesan)
    } finally {
      setIdDihapus(null)
    }
  }

  return (
    <section>
      <div className="judul">
        <h2>Anggota</h2>
        <button onClick={bukaTambah}>+ Tambah Anggota</button>
      </div>

      {sukses && <p className="info sukses">{sukses}</p>}
      {galat && <p className="info galat">{galat}</p>}

      {form && (
        <form className="kartu" onSubmit={kirim} noValidate>
          <h3>{form.id ? 'Ubah Anggota' : 'Tambah Anggota'}</h3>

          <label>Nama
            <input name="nama" value={form.nama} onChange={ubahField} />
            {galatForm.nama && <small>{galatForm.nama}</small>}
          </label>
          <label>Email
            <input name="email" type="email" value={form.email} onChange={ubahField} />
            {galatForm.email && <small>{galatForm.email}</small>}
          </label>
          <label>Telepon
            <input name="telepon" value={form.telepon} onChange={ubahField} />
            {galatForm.telepon && <small>{galatForm.telepon}</small>}
          </label>
          <label>Posisi di sanggar
            <input name="posisi" value={form.posisi} onChange={ubahField} placeholder="mis. gitaris, drummer" />
            {galatForm.posisi && <small>{galatForm.posisi}</small>}
          </label>
          <label>Status
            <select name="status" value={form.status} onChange={ubahField}>
              {STATUS.map(([nilai, label]) => (
                <option key={nilai} value={nilai}>{label}</option>
              ))}
            </select>
            {galatForm.status && <small>{galatForm.status}</small>}
          </label>

          <div className="aksi">
            <button type="submit" disabled={mengirim}>{mengirim ? 'Menyimpan...' : 'Simpan'}</button>
            <button type="button" className="sekunder" onClick={() => setForm(null)}>Batal</button>
          </div>
        </form>
      )}

      <div className="filter">
        <input
          placeholder="Cari nama atau email..."
          value={cariInput}
          onChange={(e) => setCariInput(e.target.value)}
        />
        <select
          value={status}
          onChange={(e) => {
            setStatus(e.target.value)
            setHalaman(1)
          }}
        >
          <option value="">Semua status</option>
          {STATUS.map(([nilai, label]) => (
            <option key={nilai} value={nilai}>{label}</option>
          ))}
        </select>
      </div>

      {memuat ? (
        <p>Memuat...</p>
      ) : data.length === 0 ? (
        <p>Belum ada data anggota.</p>
      ) : (
        <div className="tabel">
          <table>
            <thead>
              <tr>
                <th>Nama</th><th>Email</th><th>Telepon</th><th>Posisi</th><th>Status</th><th>Aksi</th>
              </tr>
            </thead>
            <tbody>
              {data.map((a) => (
                <tr key={a.id}>
                  <td>{a.nama}</td>
                  <td>{a.email}</td>
                  <td>{a.telepon}</td>
                  <td>{a.posisi}</td>
                  <td>{a.status}</td>
                  <td className="aksi">
                    <button className="sekunder" onClick={() => bukaUbah(a)}>Ubah</button>
                    <button className="bahaya" onClick={() => hapus(a)} disabled={idDihapus === a.id}>
                      {idDihapus === a.id ? 'Menghapus...' : 'Hapus'}
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {meta && meta.total_halaman > 1 && (
        <div className="halaman">
          <button className="sekunder" disabled={halaman <= 1} onClick={() => setHalaman((h) => h - 1)}>
            Sebelumnya
          </button>
          <span>Halaman {meta.halaman} dari {meta.total_halaman} ({meta.total} data)</span>
          <button className="sekunder" disabled={halaman >= meta.total_halaman} onClick={() => setHalaman((h) => h + 1)}>
            Berikutnya
          </button>
        </div>
      )}
    </section>
  )
}