<script>
import Layout from "../../layouts/main";
import PageHeader from "@/components/page-header";
import familyCardApi from "../../api/familyCardApi";
import Swal from 'sweetalert2'

export default {
  components: { Layout, PageHeader },
  data () {
    return {
      isLoading: false,
      items: [],
      page: 1,
      perPage: 10,
      total: 0,
      search: '',
      orderBy: 'tanggal_pembuatan_kk',
      orderDir: 'desc',
    }
  },
  mounted () {
    this.fetch()
  },
  watch: {
    page () {
      this.fetch()
    },
  },
  methods: {
    async fetch () {
      this.isLoading = true
      try {
        const { data } = await familyCardApi.list({
          page: this.page,
          perPage: this.perPage,
          search: this.search,
          orderBy: this.orderBy,
          orderDir: this.orderDir,
        })
        // Expect backend to return { data: [...], total: N }
        const { data: rows, total } = data
        this.items = rows || []
        this.total = total || 0
      } catch (err) {
        console.error('Failed loading KK list', err)
        Swal.fire({ title: 'Gagal memuat Kartu Keluarga', text: err.response?.data?.message || 'Silakan coba lagi.', icon: 'error', confirmButtonColor: '#556ee6' })
      } finally {
        this.isLoading = false
      }
    },
    handleSearch () {
      this.page = 1
      this.fetch()
    },
    changeOrder () {
      this.page = 1
      this.fetch()
    },
    async confirmDelete (row) {
      const res = await Swal.fire({
        title: 'Hapus data ini?',
        text: `Nomor KK: ${row.nomor_kk}`,
        icon: 'warning',
        showCancelButton: true,
        confirmButtonText: 'Ya, hapus',
        cancelButtonText: 'Batal',
        confirmButtonColor: '#d33',
        cancelButtonColor: '#3085d6',
      })
      if (!res.isConfirmed) return
      try {
        await familyCardApi.remove(row.id)
        Swal.fire({ title: 'Berhasil', text: 'Data berhasil dihapus', icon: 'success', confirmButtonColor: '#556ee6' })
        this.fetch()
      } catch (err) {
        console.error('Failed delete KK', err)
        Swal.fire({ title: 'Gagal menghapus', text: err.response?.data?.message || 'Silakan coba lagi.', icon: 'error', confirmButtonColor: '#556ee6' })
      }
    },
  }
}
</script>

<template>
  <Layout>
    <PageHeader title="Family Cards" />

    <BRow>
      <BCol cols="12">
        <BCard no-body>
          <BCardBody class="border-bottom">
            <div class="d-flex align-items-center">
              <BCardTitle class="mb-0 flex-grow-1">Family Card List</BCardTitle>
              <div class="flex-shrink-0">
                <router-link :to="{ name: 'family-card-add' }" class="btn btn-primary">
                  Add Family Card
                </router-link>
              </div>
            </div>
          </BCardBody>

          <BCardBody class="border-bottom">
            <BRow class="g-3 align-items-end">
              <BCol md="4">
                <label class="form-label">Search</label>
                <BInputGroup>
                  <BFormInput v-model="search" placeholder="Search KK Number / Family Head"
                    @keyup.enter="handleSearch" />
                  <BInputGroupAppend>
                    <BButton variant="secondary" @click="handleSearch">Search</BButton>
                  </BInputGroupAppend>
                </BInputGroup>
              </BCol>
              <BCol md="4">
                <label class="form-label">Order</label>
                <BInputGroup>
                  <BFormSelect v-model="orderBy" :options="[
                    { value: 'tanggal_pembuatan_kk', text: 'Creation Date' },
                    { value: 'nama_kepala_keluarga', text: 'Family Head' },
                  ]" @change="changeOrder" />
                  <BFormSelect v-model="orderDir" class="ms-2" :options="[
                    { value: 'asc', text: 'ASC' },
                    { value: 'desc', text: 'DESC' },
                  ]" @change="changeOrder" style="max-width: 120px" />
                </BInputGroup>
              </BCol>
            </BRow>
          </BCardBody>

          <BCardBody>
            <div v-if="isLoading" class="d-flex align-items-center justify-content-center py-5">
              <BSpinner label="Loading..." class="me-2" />
              <span>Loading data...</span>
            </div>
            <div v-else class="table-responsive">
              <BTableSimple class="align-middle w-100">
                <BThead>
                  <BTr>
                    <BTh>No</BTh>
                    <BTh>KK Number</BTh>
                    <BTh>Family Head</BTh>
                    <BTh>Address</BTh>
                    <BTh>Creation Date</BTh>
                    <BTh>Members</BTh>
                    <BTh>Actions</BTh>
                  </BTr>
                </BThead>
                <BTbody>
                  <BTr v-for="(row, idx) in items" :key="row.id">
                    <BTd>{{ (page - 1) * perPage + idx + 1 }}</BTd>
                    <BTd>{{ row.nomor_kk }}</BTd>
                    <BTd>{{ row.nama_kepala_keluarga }}</BTd>
                    <BTd>{{ row.alamat_rumah }}</BTd>
                    <BTd>{{ row.tanggal_pembuatan_kk }}</BTd>
                    <BTd>{{ row.anggota?.length || row.jumlah_anggota || '-' }}</BTd>
                    <BTd>
                      <div class="btn-group">
                        <router-link :to="{ name: 'family-card-view', params: { id: row.id } }"
                          class="btn btn-sm btn-soft-primary">
                          <i class="mdi mdi-eye-outline"></i>
                        </router-link>
                        <BButton size="sm" variant="soft-danger" @click="confirmDelete(row)">
                          <i class="mdi mdi-delete-outline"></i>
                        </BButton>
                      </div>
                    </BTd>
                  </BTr>
                  <BTr v-if="!items.length">
                    <BTd colspan="7" class="text-center text-muted py-4">
                      No family cards found.
                    </BTd>
                  </BTr>
                </BTbody>
              </BTableSimple>
              <div class="d-flex justify-content-between align-items-center mt-3">
                <div class="text-muted">Showing {{ Math.min((page - 1) * perPage + 1, total) }}-{{ Math.min(page * perPage,
                  total) }} of {{ total }}</div>
                <BPagination v-model="page" :per-page="perPage" :total-rows="total" align="end" pills @input="fetch" />
              </div>
            </div>
          </BCardBody>
        </BCard>
      </BCol>
    </BRow>
  </Layout>
</template>
