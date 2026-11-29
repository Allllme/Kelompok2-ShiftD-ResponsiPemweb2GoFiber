import klien from './client'

export const daftarPeminjaman = (params) =>
  klien.get('/peminjaman', { params }).then((res) => res.data)

export const simpanPeminjaman = (id, data) =>
  id ? klien.put(`/peminjaman/${id}`, data) : klien.post('/peminjaman', data)

export const hapusPeminjaman = (id) => klien.delete(`/peminjaman/${id}`)
