<script>
import Layout from "../../layouts/main";
import PageHeader from "@/components/page-header";
import visaApi from "../../api/visaApplicationApi";
import FlatPickr from 'vue-flatpickr-component'
import { FormWizard, TabContent } from '@anivive/vue3-form-wizard'
import Swal from 'sweetalert2'

export default {
  components: { Layout, PageHeader, FlatPickr, FormWizard, TabContent },
  data () {
    return {
      isNew: true, isLoading: true, isSaving: false, touched: false,
      form: {
        pas_foto: '', nama_depan: '', nama_belakang: '', tanggal_lahir: '', tempat_lahir: '', jenis_kelamin: 'Male', status_perkawinan: '', kewarganegaraan: '', nomor_nik: '',
        tipe_paspor: '', nomor_paspor: '', tempat_penerbitan_paspor: '', kantor_imigrasi_penerbitan_paspor: '', tanggal_rilis_paspor: '', tanggal_habis_paspor: '',
        tujuan_ke_jepang: '', durasi_tinggal_di_jepang: '', tanggal_sampai_di_jepang: '', bandara_tujuan: '', nama_pesawat: '', tempat_tinggal_di_jepang: '',
        nama_kumiai: '', nomor_telpon_kumiai: '', alamat_kumiai: '', alamat_ktp: '', nomor_telp_hp: '', email: '', nama_lpk: '', nomor_telp_hp_lpk: '', alamat_lpk: ''
      },
    }
  },
  computed: {
    errors () {
      const e = {}
      if (!this.form.nama_depan) e.nama_depan = 'First name is required'
      if (!this.form.nama_belakang) e.nama_belakang = 'Last name is required'
      if (!this.form.tanggal_lahir) e.tanggal_lahir = 'Birth date is required'
      if (!/^\d{4}-\d{2}-\d{2}$/.test(this.form.tanggal_lahir || '')) e.tanggal_lahir = 'Use YYYY-MM-DD format'
      if (!this.form.kewarganegaraan) e.kewarganegaraan = 'Citizenship is required'
      if (!this.form.nomor_paspor) e.nomor_paspor = 'Passport number is required'
      return e
    },
    isValid () { return Object.keys(this.errors).length === 0 }
  },
  async mounted () {
    const id = this.$route.params.id
    if (!id) { this.isNew = true; this.isLoading = false; return }
    this.isNew = false
    try { const { data } = await visaApi.getById(id); this.form = { ...this.form, ...(data?.data || {}) } }
    catch (err) { Swal.fire({ title: 'Failed to load', text: err.response?.data?.message || 'Please try again.', icon: 'error', confirmButtonColor: '#556ee6' }) }
    finally { this.isLoading = false }
  },
  methods: {
    // per-step validations for better UX
    canProceedPersonal () {
      if (!this.form.nama_depan || !this.form.nama_belakang) {
        Swal.fire({ title: 'Validation', text: 'First and last name are required.', icon: 'warning', confirmButtonColor: '#556ee6' })
        return false
      }
      if (!this.form.tanggal_lahir) {
        Swal.fire({ title: 'Validation', text: 'Birth date is required.', icon: 'warning', confirmButtonColor: '#556ee6' })
        return false
      }
      if (!this.form.kewarganegaraan) {
        Swal.fire({ title: 'Validation', text: 'Citizenship is required.', icon: 'warning', confirmButtonColor: '#556ee6' })
        return false
      }
      return true
    },
    canProceedPassport () {
      if (!this.form.nomor_paspor) {
        Swal.fire({ title: 'Validation', text: 'Passport number is required.', icon: 'warning', confirmButtonColor: '#556ee6' })
        return false
      }
      return true
    },
    async save () {
      this.touched = true
      if (!this.isValid) return Swal.fire({ title: 'Validation', text: 'Please complete required fields.', icon: 'warning', confirmButtonColor: '#556ee6' })
      this.isSaving = true
      try {
        const id = this.$route.params.id
        const res = this.isNew ? await visaApi.create(this.form) : await visaApi.update(id, this.form)
        const resultCode = res.data?.resultCode || '00'
        if (resultCode === '00') { await Swal.fire({ title: 'Saved', icon: 'success', confirmButtonColor: '#556ee6' }); this.$router.push({ name: 'visa-application-list' }) }
        else { throw new Error(res.data?.message || 'Failed to save') }
      } catch (err) {
        Swal.fire({ title: 'Failed to save', text: err.response?.data?.message || err.message || 'Please try again.', icon: 'error', confirmButtonColor: '#556ee6' })
      } finally { this.isSaving = false }
    }
  }
}
</script>

<template>
  <Layout>
    <PageHeader :title="isNew ? 'Add Visa Application' : 'Edit Visa Application'" />
    <div v-if="isLoading" class="d-flex align-items-center justify-content-center py-5">
      <BSpinner label="Loading..." class="me-2" />
      <span>Loading data...</span>
    </div>
    <div v-else>
      <BRow>
        <BCol cols="12">
          <BCard>
            <BCardBody>
              <form-wizard :hide-buttons="readOnly" color="#556ee6" :title="null" :subtitle="null">
                <tab-content title="Personal" :before-change="canProceedPersonal">
                  <fieldset :disabled="readOnly">
                    <BRow>
                      <BCol md="6"><div class="mb-3"><label class="form-label">Photo URL</label><BFormInput v-model="form.pas_foto" placeholder="https://..." /></div></BCol>
                      <BCol md="3"><div class="mb-3"><label class="form-label">First Name <span class="text-danger">*</span></label><BFormInput :class="{'is-invalid': touched && errors.nama_depan}" v-model="form.nama_depan" /></div></BCol>
                      <BCol md="3"><div class="mb-3"><label class="form-label">Last Name <span class="text-danger">*</span></label><BFormInput :class="{'is-invalid': touched && errors.nama_belakang}" v-model="form.nama_belakang" /></div></BCol>
                    </BRow>
                    <BRow>
                      <BCol md="3"><div class="mb-3"><label class="form-label">Birth Date <span class="text-danger">*</span></label><flat-pickr v-model="form.tanggal_lahir" :config="{ dateFormat: 'Y-m-d' }" class="form-control" :class="{'is-invalid': touched && errors.tanggal_lahir}" /></div></BCol>
                      <BCol md="3"><div class="mb-3"><label class="form-label">Birth Place</label><BFormInput v-model="form.tempat_lahir" /></div></BCol>
                      <BCol md="3"><div class="mb-3"><label class="form-label">Gender</label><BFormRadioGroup v-model="form.jenis_kelamin" :options="[{ text: 'Male', value: 'Male' }, { text: 'Female', value: 'Female' }]" buttons button-variant="outline-secondary" /></div></BCol>
                      <BCol md="3"><div class="mb-3"><label class="form-label">Marital Status</label><BFormSelect v-model="form.status_perkawinan" :options="['','Single','Married','Divorced','Widowed']" /></div></BCol>
                    </BRow>
                    <BRow>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Citizenship <span class="text-danger">*</span></label><BFormInput v-model="form.kewarganegaraan" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">NIK</label><BFormInput v-model="form.nomor_nik" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Phone</label><BFormInput v-model="form.nomor_telp_hp" /></div></BCol>
                    </BRow>
                  </fieldset>
                </tab-content>

                <tab-content title="Passport" :before-change="canProceedPassport">
                  <fieldset :disabled="readOnly">
                    <BRow>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Passport Type</label><BFormInput v-model="form.tipe_paspor" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Passport Number <span class="text-danger">*</span></label><BFormInput v-model="form.nomor_paspor" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Issue Place</label><BFormInput v-model="form.tempat_penerbitan_paspor" /></div></BCol>
                    </BRow>
                    <BRow>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Issue Office</label><BFormInput v-model="form.kantor_imigrasi_penerbitan_paspor" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Issue Date</label><flat-pickr v-model="form.tanggal_rilis_paspor" :config="{ dateFormat: 'Y-m-d' }" class="form-control" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Expiry Date</label><flat-pickr v-model="form.tanggal_habis_paspor" :config="{ dateFormat: 'Y-m-d' }" class="form-control" /></div></BCol>
                    </BRow>
                  </fieldset>
                </tab-content>

                <tab-content title="Travel">
                  <fieldset :disabled="readOnly">
                    <BRow>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Purpose to Japan</label><BFormInput v-model="form.tujuan_ke_jepang" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Stay Duration</label><BFormInput v-model="form.durasi_tinggal_di_jepang" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Arrival Date</label><flat-pickr v-model="form.tanggal_sampai_di_jepang" :config="{ dateFormat: 'Y-m-d' }" class="form-control" /></div></BCol>
                    </BRow>
                    <BRow>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Destination Airport</label><BFormInput v-model="form.bandara_tujuan" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Airline Name</label><BFormInput v-model="form.nama_pesawat" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Stay Address in Japan</label><BFormInput v-model="form.tempat_tinggal_di_jepang" /></div></BCol>
                    </BRow>
                  </fieldset>
                </tab-content>

                <tab-content title="Contacts & Address">
                  <fieldset :disabled="readOnly">
                    <BRow>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Kumiai Name</label><BFormInput v-model="form.nama_kumiai" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Kumiai Phone</label><BFormInput v-model="form.nomor_telpon_kumiai" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Kumiai Address</label><BFormInput v-model="form.alamat_kumiai" /></div></BCol>
                    </BRow>
                    <BRow>
                      <BCol md="4"><div class="mb-3"><label class="form-label">KTP Address</label><BFormInput v-model="form.alamat_ktp" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Email</label><BFormInput type="email" v-model="form.email" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">Phone</label><BFormInput v-model="form.nomor_telp_hp" /></div></BCol>
                    </BRow>
                    <BRow>
                      <BCol md="4"><div class="mb-3"><label class="form-label">LPK Name</label><BFormInput v-model="form.nama_lpk" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">LPK Phone</label><BFormInput v-model="form.nomor_telp_hp_lpk" /></div></BCol>
                      <BCol md="4"><div class="mb-3"><label class="form-label">LPK Address</label><BFormInput v-model="form.alamat_lpk" /></div></BCol>
                    </BRow>
                  </fieldset>
                </tab-content>
              </form-wizard>
            </BCardBody>
          </BCard>
        </BCol>
      </BRow>
      <div class="d-flex justify-content-end gap-2">
        <router-link :to="{ name: 'visa-application-list' }" class="btn btn-light">Cancel</router-link>
        <BButton variant="success" :disabled="isSaving" @click="save">
          <BSpinner small v-if="isSaving" class="me-2" /> Save
        </BButton>
      </div>
    </div>
  </Layout>
</template>
