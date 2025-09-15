import api from './index'

export default {
  async list({ page = 1, perPage = 10, search = '', orderBy = 'tanggal_pembuatan_kk', orderDir = 'desc' } = {}) {
    const res = await api.get('api/family-card', {
      params: {
        page,
        per_page: perPage,
        search,
        order_by: orderBy,
        order_dir: orderDir,
      },
    })
    const payload = res?.data?.data || {}
    const rows = Array.isArray(payload.data) ? payload.data : []
    const total = typeof payload.total === 'number' ? payload.total : Number(payload.total || 0)
    return { data: { data: rows, total } }
  },
  async getById(id) {
    return await api.get(`api/family-card/${id}`)
  },
  async create(payload) {
    return await api.post('api/family-card', payload)
  },
  async update(id, payload) {
    return await api.put(`api/family-card/${id}`, payload)
  },
  async remove(id) {
    return await api.delete(`api/family-card/${id}`)
  },
}
