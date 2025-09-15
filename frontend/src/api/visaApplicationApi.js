import api from './index'

export default {
  async list({ page = 1, perPage = 10, search = '', orderBy = 'created_at', orderDir = 'desc' } = {}) {
    const res = await api.get('api/visa-application', { params: { page, per_page: perPage, search, order_by: orderBy, order_dir: orderDir } })
    const payload = res?.data?.data || {}
    const rows = Array.isArray(payload.data) ? payload.data : []
    const total = typeof payload.total === 'number' ? payload.total : Number(payload.total || 0)
    return { data: { data: rows, total } }
  },
  async getById(id) { return await api.get(`api/visa-application/${id}`) },
  async create(payload) { return await api.post('api/visa-application', payload) },
  async update(id, payload) { return await api.put(`api/visa-application/${id}`, payload) },
  async remove(id) { return await api.delete(`api/visa-application/${id}`) },
}

