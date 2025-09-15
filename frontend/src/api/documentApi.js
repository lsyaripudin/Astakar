import api from './index'

export default {
  async printDokumen({ id, documentId }) {
    return await api.get('api/print-dokumen', {
      params: { id, documentId },
      responseType: 'blob',
    })
  },
}

