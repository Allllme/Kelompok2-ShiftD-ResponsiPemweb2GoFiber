import { useEffect, useState } from 'react'
import { daftarAlat, simpanAlat, hapusAlat } from '../api/alatMusik'
import { uraikanGalat } from '../api/galat'
import { adalahAdmin } from '../api/auth'

const KOSONG = { nama: '', jenis: '', merek: '', kondisi: 'baik', stok: 0, keterangan: '' }
const KONDISI = [
  ['baik', 'Baik'],
  ['rusak_ringan', 'Rusak ringan'],
  ['rusak_berat', 'Rusak berat'],
]

export default function AlatMusik() {
  const admin = adalahAdmin()
  const [data, setData] = useState([])
  const [meta, setMeta] = useState(null)
  const [cariInput, setCariInput] = useState('')
  const [cari, setCari] = useState('')
  const [jenis, setJenis] = useState('')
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
    daftarAlat({ cari, jenis, halaman, per_halaman: 5 })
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
  }, [cari, jenis, halaman, muatUlang])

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
      await simpanAlat(form.id, {
        nama: form.nama,
        jenis: form.jenis,
        merek: form.merek,
        kondisi: form.kondisi,
        stok: Number(form.stok),
        keterangan: form.keterangan,
      })
      setSukses(form.id ? 'Alat musik berhasil diubah' : 'Alat musik berhasil ditambahkan')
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
    if (!window.confirm(`Hapus "${a.nama}"?`)) return
    setIdDihapus(a.id)
    setGalat('')
    setSukses('')
    try {
      await hapusAlat(a.id)
      setSukses('Alat musik berhasil dihapus')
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
        <h2>Alat Musik</h2>
        {admin && <button onClick={bukaTambah}>+ Tambah Alat</button>}
      </div>

      {sukses && <p className="info sukses">{sukses}</p>}
      {galat && <p className="info galat">{galat}</p>}

      {form && (
        <form className="kartu" onSubmit={kirim} noValidate>
          <h3>{form.id ? 'Ubah Alat Musik' : 'Tambah Alat Musik'}</h3>

          <label>Nama
            <input name="nama" value={form.nama} onChange={ubahField} />
            {galatForm.nama && <small>{galatForm.nama}</small>}
          </label>
          <label>Jenis
            <input name="jenis" value={form.jenis} onChange={ubahField} placeholder="mis. gitar, perkusi" />
            {galatForm.jenis && <small>{galatForm.jenis}</small>}
          </label>
          <label>Merek
            <input name="merek" value={form.merek} onChange={ubahField} />
            {galatForm.merek && <small>{galatForm.merek}</small>}
          </label>
          <label>Kondisi
            <select name="kondisi" value={form.kondisi} onChange={ubahField}>
              {KONDISI.map(([nilai, label]) => (
                <option key={nilai} value={nilai}>{label}</option>
              ))}
            </select>
            {galatForm.kondisi && <small>{galatForm.kondisi}</small>}
          </label>
          <label>Stok
            <input name="stok" type="number" value={form.stok} onChange={ubahField} />
            {galatForm.stok && <small>{galatForm.stok}</small>}
          </label>
          <label>Keterangan
            <textarea name="keterangan" value={form.keterangan} onChange={ubahField} rows={3} />
            {galatForm.keterangan && <small>{galatForm.keterangan}</small>}
          </label>

          <div className="aksi">
            <button type="submit" disabled={mengirim}>{mengirim ? 'Menyimpan...' : 'Simpan'}</button>
            <button type="button" className="sekunder" onClick={() => setForm(null)}>Batal</button>
          </div>
        </form>
      )}

      <div className="filter">
        <input
          placeholder="Cari nama atau merek..."
          value={cariInput}
          onChange={(e) => setCariInput(e.target.value)}
        />
        <input
          placeholder="Filter jenis (mis. gitar)"
          value={jenis}
          onChange={(e) => {
            setJenis(e.target.value)
            setHalaman(1)
          }}
        />
      </div>

      {memuat ? (
        <p>Memuat...</p>
      ) : data.length === 0 ? (
        <p>Belum ada data alat musik.</p>
      ) : (
        <div className="tabel">
          <table>
            <thead>
              <tr>
                <th>Nama</th><th>Jenis</th><th>Merek</th><th>Kondisi</th><th>Stok</th>{admin && <th>Aksi</th>}
              </tr>
            </thead>
            <tbody>
              {data.map((a) => (
                <tr key={a.id}>
                  <td>{a.nama}</td>
                  <td>{a.jenis}</td>
                  <td>{a.merek}</td>
                  <td>{a.kondisi.replace('_', ' ')}</td>
                  <td>{a.stok}</td>
                  {admin && (<td className="aksi">
                    <button className="sekunder" onClick={() => bukaUbah(a)}>Ubah</button>
                    <button className="bahaya" onClick={() => hapus(a)} disabled={idDihapus === a.id}>
                      {idDihapus === a.id ? 'Menghapus...' : 'Hapus'}
                    </button>
                  </td>)}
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

