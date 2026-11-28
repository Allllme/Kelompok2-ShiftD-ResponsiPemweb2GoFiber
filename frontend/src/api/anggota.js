import klien from './client'

export const daftarAnggota = (params) =>
  klien.get('/anggota', { params }).then((res) => res.data)

// id kosong berarti tambah (POST), id terisi berarti ubah (PUT).
export const simpanAnggota = (id, data) =>
  id ? klien.put(`/anggota/${id}`, data) : klien.post('/anggota', data)

export const hapusAnggota = (id) => klien.delete(`/anggota/${id}`)