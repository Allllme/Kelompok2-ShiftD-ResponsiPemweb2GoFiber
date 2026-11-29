import { useEffect, useState } from 'react'
import { daftarAlat } from '../api/alatMusik'
import { hapusPeminjaman, daftarPeminjaman, simpanPeminjaman } from '../api/peminjaman'
import { adalahAdmin } from '../api/auth'
import { uraikanGalat } from '../api/galat'

const STATUS = [
  ['diajukan', 'Diajukan'],
  ['dipinjam', 'Dipinjam'],
  ['dikembalikan', 'Dikembalikan'],
  ['ditolak', 'Ditolak'],
]

function tanggalInput(nilai) {
  return String(nilai || '').slice(0, 10)
}

function tanggalMingguDepan() {
  const tanggal = new Date()
  tanggal.setDate(tanggal.getDate() + 7)
  return `${tanggal.getFullYear()}-${String(tanggal.getMonth() + 1).padStart(2, '0')}-${String(tanggal.getDate()).padStart(2, '0')}`
}

function tanggalHariIni() {
  const tanggal = new Date()
  return `${tanggal.getFullYear()}-${String(tanggal.getMonth() + 1).padStart(2, '0')}-${String(tanggal.getDate()).padStart(2, '0')}`
}

export default function Peminjaman() {
  const admin = adalahAdmin()
  const [data, setData] = useState([])
  const [alat, setAlat] = useState([])
  const [meta, setMeta] = useState(null)
  const [status, setStatus] = useState('')
  const [halaman, setHalaman] = useState(1)
  const [memuat, setMemuat] = useState(true)
  const [galat, setGalat] = useState('')
  const [sukses, setSukses] = useState('')
  const [form, setForm] = useState(null)
  const [galatForm, setGalatForm] = useState({})
  const [mengirim, setMengirim] = useState(false)
  const [idDihapus, setIdDihapus] = useState(null)
  const [muatUlang, setMuatUlang] = useState(0)

  useEffect(() => {
    let dibatalkan = false
    daftarPeminjaman({ status, halaman, per_halaman: 5 })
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
  }, [status, halaman, muatUlang])

  useEffect(() => {
    if (admin) return
    let dibatalkan = false
    daftarAlat({ halaman: 1, per_halaman: 100 })
      .then((res) => {
        if (!dibatalkan) setAlat(Array.isArray(res.data) ? res.data : [])
      })
      .catch((err) => {
        if (!dibatalkan) setGalat(uraikanGalat(err).pesan)
      })
    return () => {
      dibatalkan = true
    }
  }, [admin])

  function bukaTambah() {
    setForm({ alat_musik_id: '', jumlah: 1, tanggal_rencana_kembali: tanggalMingguDepan() })
    setGalatForm({})
    setGalat('')
    setSukses('')
  }

  function bukaUbah(p) {
    setForm({
      id: p.id,
      alat_musik_id: String(p.alat_musik_id),
      jumlah: p.jumlah,
      tanggal_rencana_kembali: tanggalInput(p.tanggal_rencana_kembali),
    })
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
      await simpanPeminjaman(form.id, {
        alat_musik_id: Number(form.alat_musik_id),
        jumlah: Number(form.jumlah),
        tanggal_rencana_kembali: form.tanggal_rencana_kembali,
      })
      setSukses(form.id ? 'Pengajuan berhasil diubah' : 'Peminjaman berhasil diajukan')
      setForm(null)
      setMemuat(true)
      setMuatUlang((n) => n + 1)
    } catch (err) {
      const u = uraikanGalat(err)
      setGalatForm(u.field)
      setGalat(u.pesan)
    } finally {
      setMengirim(false)
    }
  }

  async function proses(p, statusBaru) {
    setGalat('')
    setSukses('')
    try {
      await simpanPeminjaman(p.id, { status: statusBaru })
      setSukses(`Status peminjaman diubah menjadi ${statusBaru}`)
      setMemuat(true)
      setMuatUlang((n) => n + 1)
    } catch (err) {
      setGalat(uraikanGalat(err).pesan)
    }
  }

  async function hapus(p) {
    if (!window.confirm(`Hapus peminjaman alat "${p.alat_musik?.nama || ''}"?`)) return
    setIdDihapus(p.id)
    setGalat('')
    setSukses('')
    try {
      await hapusPeminjaman(p.id)
      setSukses('Peminjaman berhasil dihapus')
      setMemuat(true)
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
        <h2>Peminjaman Alat</h2>
        {!admin && <button onClick={bukaTambah}>+ Ajukan Peminjaman</button>}
      </div>

      {sukses && <p className="info sukses">{sukses}</p>}
      {galat && <p className="info galat">{galat}</p>}

      {form && (
        <form className="kartu" onSubmit={kirim} noValidate>
          <h3>{form.id ? 'Ubah Pengajuan' : 'Ajukan Peminjaman'}</h3>
          <label>Alat Musik
            <select name="alat_musik_id" value={form.alat_musik_id} onChange={ubahField}>
              <option value="">Pilih alat musik</option>
              {alat.filter((a) => a.stok > 0).map((a) => (
                <option key={a.id} value={a.id}>{a.nama} (stok {a.stok})</option>
              ))}
            </select>
            {galatForm.alat_musik_id && <small>{galatForm.alat_musik_id}</small>}
          </label>
          <label>Jumlah
            <input name="jumlah" type="number" min="1" value={form.jumlah} onChange={ubahField} />
            {galatForm.jumlah && <small>{galatForm.jumlah}</small>}
          </label>
          <label>Tanggal Rencana Kembali
            <input
              name="tanggal_rencana_kembali"
              type="date"
              min={tanggalHariIni()}
              value={form.tanggal_rencana_kembali}
              onChange={ubahField}
            />
            {galatForm.tanggal_rencana_kembali && <small>{galatForm.tanggal_rencana_kembali}</small>}
          </label>
          <div className="aksi">
            <button type="submit" disabled={mengirim}>{mengirim ? 'Menyimpan...' : 'Simpan'}</button>
            <button type="button" className="sekunder" onClick={() => setForm(null)}>Batal</button>
          </div>
        </form>
      )}

      <div className="filter">
        <select value={status} onChange={(e) => {
          setMemuat(true)
          setStatus(e.target.value)
          setHalaman(1)
        }}>
          <option value="">Semua status</option>
          {STATUS.map(([nilai, label]) => <option key={nilai} value={nilai}>{label}</option>)}
        </select>
      </div>

      {memuat ? (
        <p>Memuat...</p>
      ) : data.length === 0 ? (
        <p>Belum ada data peminjaman.</p>
      ) : (
        <div className="tabel">
          <table>
            <thead>
              <tr>
                {admin && <th>Anggota</th>}
                <th>Alat Musik</th><th>Jumlah</th><th>Tanggal Pinjam</th>
                <th>Rencana Kembali</th><th>Status</th><th>Aksi</th>
              </tr>
            </thead>
            <tbody>
              {data.map((p) => (
                <tr key={p.id}>
                  {admin && <td>{p.anggota?.nama}</td>}
                  <td>{p.alat_musik?.nama}</td>
                  <td>{p.jumlah}</td>
                  <td>{tanggalInput(p.tanggal_pinjam)}</td>
                  <td>{tanggalInput(p.tanggal_rencana_kembali)}</td>
                  <td>{STATUS.find(([nilai]) => nilai === p.status)?.[1] || p.status}</td>
                  <td className="aksi">
                    {admin && p.status === 'diajukan' && (
                      <>
                        <button onClick={() => proses(p, 'dipinjam')}>Setujui</button>
                        <button className="sekunder" onClick={() => proses(p, 'ditolak')}>Tolak</button>
                      </>
                    )}
                    {admin && p.status === 'dipinjam' && (
                      <button onClick={() => proses(p, 'dikembalikan')}>Tandai Kembali</button>
                    )}
                    {!admin && p.status === 'diajukan' && (
                      <button className="sekunder" onClick={() => bukaUbah(p)}>Ubah</button>
                    )}
                    {(admin ? p.status !== 'dipinjam' : p.status === 'diajukan') && (
                      <button className="bahaya" onClick={() => hapus(p)} disabled={idDihapus === p.id}>
                        {idDihapus === p.id ? 'Menghapus...' : 'Hapus'}
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {meta && meta.total_halaman > 1 && (
        <div className="halaman">
          <button className="sekunder" disabled={halaman <= 1} onClick={() => {
            setMemuat(true)
            setHalaman((h) => h - 1)
          }}>Sebelumnya</button>
          <span>Halaman {halaman} dari {meta.total_halaman}</span>
          <button className="sekunder" disabled={halaman >= meta.total_halaman} onClick={() => {
            setMemuat(true)
            setHalaman((h) => h + 1)
          }}>Berikutnya</button>
        </div>
      )}
    </section>
  )
}
