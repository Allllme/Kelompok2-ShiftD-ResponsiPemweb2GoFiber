// Mengubah galat Axios menjadi pesan umum dan pesan per field (dari respons 422).
export function uraikanGalat(err) {
  if (!err.response) {
    return { pesan: 'Tidak dapat menghubungi server', field: {} }
  }
  const data = err.response.data
  const field = {}
  if (Array.isArray(data?.galat)) {
    data.galat.forEach((g) => {
      field[g.field] = g.pesan
    })
  }
  return { pesan: data?.pesan || 'Terjadi kesalahan', field }
}
