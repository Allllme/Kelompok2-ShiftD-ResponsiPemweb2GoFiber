import klien from './client'

export const registrasi = (data) =>
  klien.post('/auth/registrasi', data).then((res) => res.data)

export const login = (data) =>
  klien.post('/auth/login', data).then((res) => res.data)

export const ambilProfil = () =>
  klien.get('/auth/profil').then((res) => res.data)

export const logout = () =>
  klien.post('/auth/logout').then((res) => res.data)

// ---- Sesi di browser (sessionStorage) ----
// Token dipakai interceptor di client.js. Data pengguna dipakai untuk menampilkan
// nama dan menyembunyikan menu sesuai peran.
export function simpanSesi(data) {
  sessionStorage.setItem('token', data.token)
  sessionStorage.setItem('pengguna', JSON.stringify(data.pengguna))
}

export function hapusSesi() {
  sessionStorage.removeItem('token')
  sessionStorage.removeItem('pengguna')
}

export function adaSesi() {
  return Boolean(sessionStorage.getItem('token'))
}

export function ambilPengguna() {
  try {
    return JSON.parse(sessionStorage.getItem('pengguna'))
  } catch {
    return null
  }
}

export function adalahAdmin() {
  return ambilPengguna()?.peran === 'admin'
}