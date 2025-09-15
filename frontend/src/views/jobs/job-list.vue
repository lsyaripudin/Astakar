<script>
import Layout from "../../layouts/main";
import PageHeader from "@/components/page-header";
import pagination from "@/components/common/pagination";
import flatPickr from "vue-flatpickr-component";
import "flatpickr/dist/flatpickr.css";
import axios from 'axios';
import { authHeader } from '../../helpers/authservice/auth-header';

// import { jobslist } from '@/views/jobs/joblistData';

/**
 * Starter component
 */
export default {
  components: { Layout, PageHeader, flatPickr, pagination },
  data() {
  return {
    siswaList: [],
    value1: null,
    status1: null,
    searchQuery: null,
    page: 1,
    perPage: 7,
    resultQuery: []
  }
},

  watch: {
  searchQuery(newVal) {
    if (newVal) {
      const search = newVal.toLowerCase();
      this.resultQuery = this.siswaList.filter((data) => {
        return (
          data.nama.toLowerCase().includes(search) ||
          data.alamat.toLowerCase().includes(search) ||
          data.kelas.toLowerCase().includes(search)
        );
      });
    } else {
      this.resultQuery = this.siswaList;
    }
  }
},
  computed: {
    displayedPosts() {
      return this.siswaList;
    },
  },
  mounted() {
  this.getSiswaList();
},
  methods: {
  getSiswaList() {
    axios.get('http://localhost:8001/api/get-siswa', {
        headers: authHeader()
    }).then(response => {
            this.siswaList = response.data.data;
    this.resultQuery = this.siswaList;
    }).catch(error => {
        console.error(error);
    });
  },
  paginate(data) {
    const from = (this.page - 1) * this.perPage;
    const to = this.page * this.perPage;
    return data.slice(from, to);
  },

printDokumen(siswa, jenisDokumen) {
  const dokumenMap = {
    dokumen1: "Dokumen1-3.docx",
    dokumen2: "Dokumen1-3[SBR].docx",
    dokumen3: "Dokumen1-20.docx",
    dokumen4: "Dokumen1-20[SBR].docx",
    dokumen5: "Dokumen1-21.docx",
    dokumen6: "Dokumen1-21[SBR].docx",
    dokumen7: "Dokumen1-39.docx",
  };

  const fileName = dokumenMap[jenisDokumen];
  if (!fileName) {
    console.error("Jenis dokumen tidak valid:", jenisDokumen);
    return;
  }

  // Download dokumen dari backend
  axios({
    url: `http://localhost:8001/static/${fileName}`,
    method: 'GET',
    responseType: 'blob', // penting agar bisa download file
  })
    .then(response => {
      const blob = new Blob([response.data], { type: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document' });
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.setAttribute('download', fileName);
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
    })
    .catch(error => {
      console.error("Gagal mengunduh dokumen:", error);
    });
}

}
};
</script>
<template>
  <Layout>
    <PageHeader :title="$t('menuitems.jobs.text')" pageTitle="Jobs" />

    <BRow>
      <BCol lg="12">
        <BCard no-body>
          <BCardBody class="border-bottom">
            <div class="d-flex align-items-center">
              <BCardTitle class="mb-0 flex-grow-1">{{ $t('menuitems.jobs.list.job-list') }}</BCardTitle>

              <div class="flex-shrink-0">
                <BLink href="#!" class="btn btn-primary me-1">Tambah Data Siswa</BLink>
                <BLink href="#!" class="btn btn-light me-1"><i class="mdi mdi-refresh"></i></BLink>

                <BDropdown variant="success" class="job-list-dropdown">
                  <template #button-content><i class="mdi mdi-dots-vertical"></i>
                  </template>
                  <BDropdownItem href="#">Action</BDropdownItem>
                  <BDropdownItem href="#">Another action</BDropdownItem>
                  <BDropdownItem href="#">Something else here</BDropdownItem>
                </BDropdown>
              </div>
            </div>
          </BCardBody>

          <BCardBody class="border-bottom">
            <BRow class="g-3">
              <BCol xxl="4" lg="6">
                <BFormInput type="text" class="form-control search" placeholder="Search for ..." v-model="searchQuery" />
              </BCol>
              
              <BCol xxl="2" lg="6">
                <select v-model="status1" :close-on-select="true" :searchable="true" placeholder="Status" :create-option="true" class="form-select" id="idStatus" aria-label="Default select example">
                  <option value="all">Status</option>
                  <option value="Active">Active</option>
                  <option value="New">New</option>
                  <option value="Close">Close</option>
                </select>
              </BCol>

              <BCol xxl="2" lg="6">
                <select id="idType" aria-label="Default select example" v-model="value1" :close-on-select="true" :searchable="true" :create-option="true" placeholder="Select Type"  class="form-select">
                  <option value="all">Select Type</option>
                  <option value="Full Time">Full Time</option>
                  <option value="Part Time">Part Time</option>
                </select>
              </BCol>

              <BCol xxl="2" lg="6">
                <flat-pickr v-model="date6" :config="defaultDateConfig" class="form-control" placeholder="Select date"></flat-pickr>
              </BCol>

              <BCol xxl="2" lg="6">
                <BButton variant="soft-secondary" @click="SearchData" class="w-100"> <i class="mdi mdi-filter-outline align-middle"></i>
                  Filter
                </BButton>
              </BCol>
            </BRow>
          </BCardBody>

          <BCardBody>
            <div class="table-responsive">
              <BTableSimple class="align-middle dt-responsive nowrap w-100 table-check" id="job-list">
                <BThead>
                  <BTr>
                    <BTh scope="col">No</BTh>
                    <BTh scope="col">Nama</BTh>
                    <BTh scope="col">NIK</BTh>
                    <BTh scope="col">Email</BTh>
                    <BTh scope="col">Tempat Lahir</BTh>
                    <BTh scope="col">Tanggal Lahir</BTh>
                    <BTh scope="col">Jenis Kelamin</BTh>
                    <BTh scope="col">Alamat</BTh>
                    <BTh scope="col">Agama</BTh>
                    <BTh scope="col">Status Perkawinan</BTh>
                    <BTh scope="col">Action</BTh>
                  </BTr>
                </BThead>

                <BTbody>
                  <BTr v-for="(siswa, index) in paginate(resultQuery)" :key="siswa.id">
                    <BTh scope="row">{{ index + 1 }}</BTh>
                    <BTd>{{ siswa.name }}</BTd>
                    <BTd>{{ siswa.nik }}</BTd>
                    <BTd>{{ siswa.email }}</BTd>
                    <BTd>{{ siswa.tempat_lahir }}</BTd>
                    <BTd>{{ siswa.tanggal_lahir }}</BTd>
                    <BTd>{{ siswa.jenis_kelamin }}</BTd>
                    <BTd>{{ siswa.alamat }}</BTd>
                    <BTd>{{ siswa.agama }}</BTd>
                    <BTd>
                      <span v-if="siswa.status_perkawinan === 'Belum Kawin'" class="badge bg-success">
                        {{ siswa.status_perkawinan }}
                      </span>
                      <span v-else-if="siswa.status_perkawinan === 'Kawin'" class="badge bg-info">
                        {{ siswa.status_perkawinan }}
                      </span>
                    </BTd>
                    <BTd>
                      <ul class="list-unstyled hstack gap-1 mb-0">
                        <li data-bs-toggle="tooltip" data-bs-placement="top" aria-label="View">
                          <router-link to="/jobs/job-details" class="btn btn-sm btn-soft-primary"><i class="mdi mdi-eye-outline"></i></router-link>
                        </li>
                          <BDropdown
                              size="sm"
                              variant="soft-info"
                              toggle-class="btn btn-sm d-flex align-items-center gap-1"
                            >
                              <template #button-content>
                                <i class="mdi mdi-printer"></i>
                                Print
                              </template>

                              <BDropdownItem @click="printDokumen(siswa, 'dokumen1')">
                                <i class="mdi mdi-file-outline me-2"></i> Dokumen 1-3
                              </BDropdownItem>
                              <BDropdownItem @click="printDokumen(siswa, 'dokumen2')">
                                <i class="mdi mdi-file-document-outline me-2"></i> Dokumen 1-3 (SBR)
                              </BDropdownItem>
                              <BDropdownItem @click="printDokumen(siswa, 'dokumen3')">
                                <i class="mdi mdi-file-chart-outline me-2"></i> Dokumen 1-20
                              </BDropdownItem>
                              <BDropdownItem @click="printDokumen(siswa, 'dokumen4')">
                                <i class="mdi mdi-file-chart-outline me-2"></i> Dokumen 1-20 (SBR)
                              </BDropdownItem>
                              <BDropdownItem @click="printDokumen(siswa, 'dokumen5')">
                                <i class="mdi mdi-file-chart-outline me-2"></i> Dokumen 1-21
                              </BDropdownItem>
                              <BDropdownItem @click="printDokumen(siswa, 'dokumen6')">
                                <i class="mdi mdi-file-chart-outline me-2"></i> Dokumen 1-21 (SBR)
                              </BDropdownItem>
                              <BDropdownItem @click="printDokumen(siswa, 'dokumen7')">
                                <i class="mdi mdi-file-chart-outline me-2"></i> Dokumen 1-39
                              </BDropdownItem>
                            </BDropdown>
                        <li data-bs-toggle="tooltip" data-bs-placement="top" aria-label="Delete">
                          <Blink href="#jobDelete" data-bs-toggle="modal" class="btn btn-sm btn-soft-danger"><i class="mdi mdi-delete-outline"></i></Blink>
                        </li>
                      </ul>
                    </BTd>
                  </BTr>
                </BTbody>
              </BTableSimple>
            </div>

            <BRow class="justify-content-between align-items-center">
              <BCol class="col-auto me-auto">
                <p class="text-muted mb-0">Showing <b>1</b> to <b>12</b> of <b>45</b> entries</p>
              </BCol>
              <BCol class="col-auto">
                <BCard no-body class="d-inline-block ms-auto mb-0">
                  <BCardBody class="p-2">
                    <nav aria-label="Page navigation example" class="mb-0">
                      <pagination />
                    </nav>
                  </BCardBody>
                </BCard>
              </BCol>
            </BRow>

          </BCardBody>
        </BCard>
      </BCol>
    </BRow>
  </Layout>
</template>