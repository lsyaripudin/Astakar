<script>
import Layout from "../../layouts/main";
import PageHeader from "@/components/page-header";
import visaApi from "../../api/visaApplicationApi";
import Swal from 'sweetalert2'

export default {
  components: { Layout, PageHeader },
  data () { return { isLoading: false, items: [], page: 1, perPage: 10, total: 0, search: '', orderBy: 'created_at', orderDir: 'desc' } },
  mounted () { this.fetch() },
  watch: { page () { this.fetch() } },
  methods: {
    async fetch () {
      this.isLoading = true
      try {
        const { data } = await visaApi.list({ page: this.page, perPage: this.perPage, search: this.search, orderBy: this.orderBy, orderDir: this.orderDir })
        const { data: rows, total } = data
        this.items = rows || []
        this.total = total || 0
      } catch (err) {
        Swal.fire({ title: 'Failed to load', text: err.response?.data?.message || 'Please try again.', icon: 'error', confirmButtonColor: '#556ee6' })
      } finally { this.isLoading = false }
    },
    handleSearch () { this.page = 1; this.fetch() },
    changeOrder () { this.page = 1; this.fetch() },
    async confirmDelete (row) {
      const res = await Swal.fire({ title: 'Delete this item?', text: `Passport: ${row.passport_number}`, icon: 'warning', showCancelButton: true, confirmButtonText: 'Yes, delete', cancelButtonText: 'Cancel', confirmButtonColor: '#d33', cancelButtonColor: '#3085d6' })
      if (!res.isConfirmed) return
      try { await visaApi.remove(row.id); Swal.fire({ title: 'Deleted', icon: 'success', confirmButtonColor: '#556ee6' }); this.fetch() }
      catch (err) { Swal.fire({ title: 'Failed', text: err.response?.data?.message || 'Please try again.', icon: 'error', confirmButtonColor: '#556ee6' }) }
    },
  }
}
</script>

<template>
  <Layout>
    <PageHeader title="Visa Applications" />
    <BRow>
      <BCol cols="12">
        <BCard no-body>
          <BCardBody class="border-bottom">
            <div class="d-flex align-items-center">
              <BCardTitle class="mb-0 flex-grow-1">Visa Application List</BCardTitle>
              <div class="flex-shrink-0">
                <router-link :to="{ name: 'visa-application-add' }" class="btn btn-primary">Add Visa
                  Application</router-link>
              </div>
            </div>
          </BCardBody>
          <BCardBody class="border-bottom">
            <BRow class="g-3 align-items-end">
              <BCol md="4">
                <label class="form-label">Search</label>
                <BInputGroup>
                  <BFormInput v-model="search" placeholder="Search Name / Passport" @keyup.enter="handleSearch" />
                  <BInputGroupAppend>
                    <BButton variant="secondary" @click="handleSearch">Search</BButton>
                  </BInputGroupAppend>
                </BInputGroup>
              </BCol>
              <BCol md="4">
                <label class="form-label">Order</label>
                <BInputGroup>
                  <BFormSelect v-model="orderBy" :options="[
                    { value: 'created_at', text: 'Created' },
                    { value: 'last_name', text: 'Last Name' },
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
                    <BTh>Name</BTh>
                    <BTh>Gender</BTh>
                    <BTh>Passport</BTh>
                    <BTh>Created</BTh>
                    <BTh>Actions</BTh>
                  </BTr>
                </BThead>
                <BTbody>
                  <BTr v-for="(row, idx) in items" :key="row.id">
                    <BTd>{{ (page - 1) * perPage + idx + 1 }}</BTd>
                    <BTd>{{ row.nama_belakang || row.last_name }}, {{ row.nama_depan || row.first_name }}</BTd>
                    <BTd>{{ row.jenis_kelamin || row.gender }}</BTd>
                    <BTd>{{ row.nomor_paspor || row.passport_number }}</BTd>
                    <BTd>{{ row.created_at ? new Date(row.created_at).toLocaleDateString() : '' }}</BTd>
                    <BTd>
                      <div class="btn-group">
                        <router-link :to="{ name: 'visa-application-view', params: { id: row.id } }"
                          class="btn btn-sm btn-soft-primary"><i class="mdi mdi-eye-outline"></i></router-link>
                        <BButton size="sm" variant="soft-danger" @click="confirmDelete(row)"><i
                            class="mdi mdi-delete-outline"></i></BButton>
                      </div>
                    </BTd>
                  </BTr>
                  <BTr v-if="!items.length">
                    <BTd colspan="6" class="text-center text-muted py-4">No applications found.</BTd>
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
