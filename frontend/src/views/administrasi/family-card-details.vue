<script>
import Layout from "../../layouts/main";
import PageHeader from "@/components/page-header";
import familyCardApi from "../../api/familyCardApi";
import FlatPickr from 'vue-flatpickr-component'
import Swal from 'sweetalert2'

export default {
  components: { Layout, PageHeader, FlatPickr },
  data () {
    return {
      isNew: true,
      isLoading: true,
      isSaving: false,
      touched: false,
      // Data KK
      form: {
        tanggal_pembuatan_kk: '',
        nama_kepala_bagian_pengurus_kk: '',
        nip_kepala_bagian_pengurus_kk: '',
        nomor_kk: '',
        nama_kepala_keluarga: '',
        alamat_rumah: '',
        rt_rw: '',
        desa_kelurahan: '',
        kecamatan: '',
        kabupaten_kota: '',
        provinsi: '',
        kode_pos: '',
        anggota: [],
      },
      // Anggota baru helper
      anggotaBaru: {
        nama_lengkap: '', nik: '', jenis_kelamin_kanji: '', tempat_lahir: '', tanggal_lahir: '', agama: '', pendidikan: '', pekerjaan: '', golongan_darah: '', status_perkawinan: '', status_dalam_rumah_tangga: '', kewarganegaraan: '', nomor_paspor: '', nomor_kitas_kitap: '', nama_ayah: '', nama_ibu: ''
      },
      showMoreMemberFields: false,
      // select options
      religionOptions: [
        { value: '', text: 'Select Religion' },
        { value: 'Islam', text: 'Islam' },
        { value: 'Christian', text: 'Christian' },
        { value: 'Catholic', text: 'Catholic' },
        { value: 'Hindu', text: 'Hindu' },
        { value: 'Buddhist', text: 'Buddhist' },
        { value: 'Confucian', text: 'Confucian' },
        { value: 'Other', text: 'Other' },
      ],
      educationOptions: [
        { value: '', text: 'Select Education' },
        { value: 'Primary School', text: 'Primary School' },
        { value: 'Junior High School', text: 'Junior High School' },
        { value: 'Senior High School', text: 'Senior High School' },
        { value: 'Diploma', text: 'Diploma' },
        { value: 'Bachelor', text: 'Bachelor' },
        { value: 'Master', text: 'Master' },
        { value: 'Doctorate', text: 'Doctorate' },
      ],
      bloodTypeOptions: [
        { value: '', text: 'Select Blood Type' },
        { value: 'A', text: 'A' },
        { value: 'B', text: 'B' },
        { value: 'AB', text: 'AB' },
        { value: 'O', text: 'O' },
      ],
      maritalStatusOptions: [
        { value: '', text: 'Select Marital Status' },
        { value: 'Single', text: 'Single' },
        { value: 'Married', text: 'Married' },
        { value: 'Divorced', text: 'Divorced' },
        { value: 'Widowed', text: 'Widowed' },
      ],
      householdRoleOptions: [
        { value: '', text: 'Select Household Role' },
        { value: 'Head', text: 'Head' },
        { value: 'Spouse', text: 'Spouse' },
        { value: 'Child', text: 'Child' },
        { value: 'Parent', text: 'Parent' },
        { value: 'Other', text: 'Other' },
      ],
      citizenshipOptions: [
        { value: '', text: 'Select Citizenship' },
        { value: 'Indonesian', text: 'Indonesian' },
        { value: 'Foreign', text: 'Foreign' },
      ],
    }
  },
  computed: {
    errors () {
      const e = {}
      if (!this.form.tanggal_pembuatan_kk) e.tanggal_pembuatan_kk = 'Creation date is required'
      if (!this.form.nomor_kk) e.nomor_kk = 'KK Number is required'
      if (!this.form.nama_kepala_keluarga) e.nama_kepala_keluarga = 'Family Head Name is required'
      // basic date format check (yyyy-mm-dd)
      const d = this.form.tanggal_pembuatan_kk
      if (d && !/^\d{4}-\d{2}-\d{2}$/.test(d)) e.tanggal_pembuatan_kk = 'Use YYYY-MM-DD format'
      return e
    },
    isValid () { return Object.keys(this.errors).length === 0 }
  },
  async mounted () {
    const id = this.$route.params.id
    if (!id) {
      this.isNew = true
      this.isLoading = false
      return
    }
    this.isNew = false
    try {
      const { data } = await familyCardApi.getById(id)
      this.form = { ...this.form, ...(data?.data || {}) }
      if (!Array.isArray(this.form.anggota)) this.form.anggota = []
    } catch (err) {
      console.error('Failed load KK', err)
      Swal.fire({ title: 'Gagal memuat data', text: err.response?.data?.message || 'Silakan coba lagi.', icon: 'error', confirmButtonColor: '#556ee6' })
    } finally {
      this.isLoading = false
    }
  },
  methods: {
    addAnggota () {
      if (!this.anggotaBaru.nama_lengkap) {
        return Swal.fire({ title: 'Validation', text: 'Member full name is required', icon: 'warning', confirmButtonColor: '#556ee6' })
      }
      this.form.anggota.push({ ...this.anggotaBaru })
      Object.keys(this.anggotaBaru).forEach(k => this.anggotaBaru[k] = '')
    },
    removeAnggota (idx) {
      this.form.anggota.splice(idx, 1)
    },
    async save () {
      this.touched = true
      if (!this.isValid) {
        return Swal.fire({ title: 'Validation', text: 'Please complete required fields.', icon: 'warning', confirmButtonColor: '#556ee6' })
      }
      this.isSaving = true
      try {
        let res
        if (this.isNew) {
          res = await familyCardApi.create(this.form)
        } else {
          res = await familyCardApi.update(this.$route.params.id, this.form)
        }
        const resultCode = res.data?.resultCode || '00'
        if (resultCode === '00') {
          await Swal.fire({ title: 'Berhasil', text: 'Data berhasil disimpan.', icon: 'success', confirmButtonColor: '#556ee6' })
          this.$router.push({ name: 'family-card-list' })
        } else {
          throw new Error(res.data?.message || 'Gagal menyimpan')
        }
      } catch (err) {
        console.error('Failed save KK', err)
        Swal.fire({ title: 'Gagal menyimpan', text: err.response?.data?.message || err.message || 'Silakan coba lagi.', icon: 'error', confirmButtonColor: '#556ee6' })
      } finally {
        this.isSaving = false
      }
    }
  }
}
</script>

<template>
  <Layout>
    <PageHeader :title="isNew ? 'Add Family Card' : 'Edit Family Card'" />

    <div v-if="isLoading" class="d-flex align-items-center justify-content-center py-5">
      <BSpinner label="Loading..." class="me-2" />
      <span>Memuat data...</span>
    </div>
    <div v-else>
      <BRow>
        <BCol cols="12">
          <BCard>
            <BCardBody>
              <BRow>
                <BCol md="6">
                  <div class="mb-3">
                    <label class="form-label">Creation Date <span class="text-danger">*</span></label>
                    <flat-pickr
                      v-model="form.tanggal_pembuatan_kk"
                      :config="{ dateFormat: 'Y-m-d' }"
                      class="form-control"
                      :class="{'is-invalid': touched && errors.tanggal_pembuatan_kk}"
                    />
                    <div class="invalid-feedback" v-if="touched && errors.tanggal_pembuatan_kk">{{ errors.tanggal_pembuatan_kk }}</div>
                  </div>
                </BCol>
                <BCol md="6">
                  <div class="mb-3">
                    <label class="form-label">KK Number <span class="text-danger">*</span></label>
                    <BFormInput :class="{'is-invalid': touched && errors.nomor_kk}" v-model="form.nomor_kk" />
                    <div class="invalid-feedback" v-if="touched && errors.nomor_kk">{{ errors.nomor_kk }}</div>
                  </div>
                </BCol>
              </BRow>

              <BRow>
                <BCol md="6">
                  <div class="mb-3">
                    <label class="form-label">KK Admin Head Name</label>
                    <BFormInput v-model="form.nama_kepala_bagian_pengurus_kk" />
                  </div>
                </BCol>
                <BCol md="6">
                  <div class="mb-3">
                    <label class="form-label">KK Admin Head NIP</label>
                    <BFormInput v-model="form.nip_kepala_bagian_pengurus_kk" />
                  </div>
                </BCol>
              </BRow>

              <BRow>
                <BCol md="6">
                  <div class="mb-3">
                    <label class="form-label">Family Head Name <span class="text-danger">*</span></label>
                    <BFormInput :class="{'is-invalid': touched && errors.nama_kepala_keluarga}" v-model="form.nama_kepala_keluarga" />
                    <div class="invalid-feedback" v-if="touched && errors.nama_kepala_keluarga">{{ errors.nama_kepala_keluarga }}</div>
                  </div>
                </BCol>
                <BCol md="6">
                  <div class="mb-3">
                    <label class="form-label">Home Address</label>
                    <BFormInput v-model="form.alamat_rumah" />
                  </div>
                </BCol>
              </BRow>

              <BRow>
                <BCol md="3"><div class="mb-3"><label class="form-label">RT/RW</label><BFormInput v-model="form.rt_rw" /></div></BCol>
                <BCol md="3"><div class="mb-3"><label class="form-label">Village</label><BFormInput v-model="form.desa_kelurahan" /></div></BCol>
                <BCol md="3"><div class="mb-3"><label class="form-label">District</label><BFormInput v-model="form.kecamatan" /></div></BCol>
                <BCol md="3"><div class="mb-3"><label class="form-label">City/Regency</label><BFormInput v-model="form.kabupaten_kota" /></div></BCol>
              </BRow>

              <BRow>
                <BCol md="6"><div class="mb-3"><label class="form-label">Province</label><BFormInput v-model="form.provinsi" /></div></BCol>
                <BCol md="6"><div class="mb-3"><label class="form-label">Postal Code</label><BFormInput v-model="form.kode_pos" /></div></BCol>
              </BRow>
            </BCardBody>
          </BCard>
        </BCol>
      </BRow>

      <BRow>
        <BCol cols="12">
          <BCard>
            <BCardHeader class="d-flex justify-content-between align-items-center">
              <h5 class="mb-0">Family Members</h5>
            </BCardHeader>
            <BCardBody>
              <!-- Form tambah anggota -->
              <div class="mb-2 fw-semibold">Add Family Member</div>
              <BRow class="g-3 mb-2">
                <BCol md="6">
                  <label class="form-label">Full Name <span class="text-danger">*</span></label>
                  <BFormInput v-model="anggotaBaru.nama_lengkap" placeholder="e.g. John Doe" />
                </BCol>
                <BCol md="6">
                  <label class="form-label">NIK</label>
                  <BFormInput v-model="anggotaBaru.nik" placeholder="e.g. 3173xxxxxx" />
                </BCol>
              </BRow>
              <BRow class="g-3 mb-2">
                <BCol md="6">
                  <label class="form-label">Gender (Kanji)</label>
                  <div>
                    <BFormRadioGroup
                      v-model="anggotaBaru.jenis_kelamin_kanji"
                      :options="[
                        { text: 'Male (男)', value: '男' },
                        { text: 'Female (女)', value: '女' },
                      ]"
                      buttons
                      button-variant="outline-secondary"
                      size="sm"
                      class="gap-2"
                    />
                  </div>
                </BCol>
                <BCol md="3">
                  <label class="form-label">Birth Place</label>
                  <BFormInput v-model="anggotaBaru.tempat_lahir" />
                </BCol>
                <BCol md="3">
                  <label class="form-label">Birth Date</label>
                  <flat-pickr
                    v-model="anggotaBaru.tanggal_lahir"
                    :config="{ dateFormat: 'Y-m-d' }"
                    class="form-control"
                  />
                </BCol>
              </BRow>

              <div class="d-flex align-items-center justify-content-between mb-2">
                <BButton size="sm" variant="link" @click="showMoreMemberFields = !showMoreMemberFields">
                  <span v-if="!showMoreMemberFields">Show more fields</span>
                  <span v-else>Hide additional fields</span>
                </BButton>
              </div>

              <BCollapse v-model="showMoreMemberFields">
                <BRow class="g-3 mb-2">
                  <BCol md="4">
                    <label class="form-label">Religion</label>
                    <BFormSelect v-model="anggotaBaru.agama" :options="religionOptions" />
                  </BCol>
                  <BCol md="4">
                    <label class="form-label">Education</label>
                    <BFormSelect v-model="anggotaBaru.pendidikan" :options="educationOptions" />
                  </BCol>
                  <BCol md="4">
                    <label class="form-label">Occupation</label>
                    <BFormInput v-model="anggotaBaru.pekerjaan" />
                  </BCol>
                </BRow>
                <BRow class="g-3 mb-2">
                  <BCol md="4">
                    <label class="form-label">Blood Type</label>
                    <BFormSelect v-model="anggotaBaru.golongan_darah" :options="bloodTypeOptions" />
                  </BCol>
                  <BCol md="4">
                    <label class="form-label">Marital Status</label>
                    <BFormSelect v-model="anggotaBaru.status_perkawinan" :options="maritalStatusOptions" />
                  </BCol>
                  <BCol md="4">
                    <label class="form-label">Household Role</label>
                    <BFormSelect v-model="anggotaBaru.status_dalam_rumah_tangga" :options="householdRoleOptions" />
                  </BCol>
                </BRow>
                <BRow class="g-3 mb-2">
                  <BCol md="4">
                    <label class="form-label">Citizenship</label>
                    <BFormSelect v-model="anggotaBaru.kewarganegaraan" :options="citizenshipOptions" />
                  </BCol>
                  <BCol md="4">
                    <label class="form-label">Passport Number</label>
                    <BFormInput v-model="anggotaBaru.nomor_paspor" />
                  </BCol>
                  <BCol md="4">
                    <label class="form-label">KITAS/KITAP Number</label>
                    <BFormInput v-model="anggotaBaru.nomor_kitas_kitap" />
                  </BCol>
                </BRow>
                <BRow class="g-3 mb-3">
                  <BCol md="6">
                    <label class="form-label">Father's Name</label>
                    <BFormInput v-model="anggotaBaru.nama_ayah" />
                  </BCol>
                  <BCol md="6">
                    <label class="form-label">Mother's Name</label>
                    <BFormInput v-model="anggotaBaru.nama_ibu" />
                  </BCol>
                </BRow>
              </BCollapse>

              <div class="d-flex justify-content-end mb-3">
                <BButton variant="success" @click="addAnggota">
                  <i class="mdi mdi-plus me-1"></i>
                  Add Member
                </BButton>
              </div>

              <div class="table-responsive">
                <BTableSimple class="align-middle w-100">
                  <BThead>
                    <BTr>
                      <BTh>#</BTh>
                      <BTh>Name</BTh>
                      <BTh>NIK</BTh>
                      <BTh>Gender (Kanji)</BTh>
                      <BTh>Birth</BTh>
                      <BTh>Actions</BTh>
                    </BTr>
                  </BThead>
                  <BTbody>
                    <BTr v-for="(a, i) in form.anggota" :key="i">
                      <BTd>{{ i+1 }}</BTd>
                      <BTd>{{ a.nama_lengkap }}</BTd>
                      <BTd>{{ a.nik }}</BTd>
                      <BTd>{{ a.jenis_kelamin_kanji }}</BTd>
                      <BTd>{{ a.tempat_lahir }} / {{ a.tanggal_lahir }}</BTd>
                      <BTd><BButton size="sm" variant="soft-danger" @click="removeAnggota(i)"><i class="mdi mdi-delete-outline"></i></BButton></BTd>
                    </BTr>
                    <BTr v-if="!form.anggota?.length">
                      <BTd colspan="6" class="text-center text-muted">No members added yet</BTd>
                    </BTr>
                  </BTbody>
                </BTableSimple>
              </div>
            </BCardBody>
          </BCard>
        </BCol>
      </BRow>

      <div class="d-flex justify-content-end gap-2">
        <router-link :to="{ name: 'family-card-list' }" class="btn btn-light">Cancel</router-link>
        <BButton variant="success" :disabled="isSaving" @click="save">
          <BSpinner small v-if="isSaving" class="me-2" /> Save
        </BButton>
      </div>
    </div>
  </Layout>
</template>
