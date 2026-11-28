import axios from 'axios'

// Alamat API dibaca dari environment Vite. Saat produksi (satu URL dengan backend) cukup '/api'.
const klien = axios.create({
  baseURL: import.meta.env.VITE_API_URL || '/api',
})

// Pasang token (bila ada) pada setiap permintaan.
klien.interceptors.request.use((config) => {
  const token = sessionStorage.getItem('token')
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

// Respons 401 (token tidak ada atau kedaluwarsa) mengarahkan pengguna ke halaman login.
klien.interceptors.response.use(
  (res) => res,
  (err) => {
    const url = err.config?.url || ''
    if (err.response?.status === 401 && !url.includes('/auth/login')) {
      sessionStorage.removeItem('token')
      window.location.href = '/login'
    }
    return Promise.reject(err)
  },
)

export default klien
