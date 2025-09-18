import api from './index'

export default {
  async getAllStudent() {
    return await api.get('api/get-siswa')
  },
  async getStudent(id) {
    return await api.get('api/get-siswa', {
      params: { id },
    })
  },
  async addStudent(payload) {
    return await api.post('api/insert-siswa', payload)
  },
  async updateStudent(id, payload) {
    return await api.put(`api/update-siswa?id=${id}`, payload)
  },
  async deleteStudent(id) {
    return await api.delete('api/delete-siswa', {
      params: { id },
    })
  },
  async downloadStudentListPdf() {
    return await api.get('api/siswa-list/pdf', {
      responseType: 'blob',
    })
  },
}
