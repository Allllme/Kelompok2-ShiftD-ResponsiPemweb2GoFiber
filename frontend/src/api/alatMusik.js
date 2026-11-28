import klien from './client'

export const daftarAlat = (params) =>
  klien.get('/alat-musik', { params }).then((res) => res.data)

// id kosong berarti tambah (POST), id terisi berarti ubah (PUT).
export const simpanAlat = (id, data) =>
  id ? klien.put(`/alat-musik/${id}`, data) : klien.post('/alat-musik', data)

export const hapusAlat = (id) => klien.delete(`/alat-musik/${id}`)
