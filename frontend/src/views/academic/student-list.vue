<script>
import Layout from "../../layouts/main";
import PageHeader from "@/components/page-header";
// import flatPickr from "vue-flatpickr-component";
import "flatpickr/dist/flatpickr.css";
import documentApi from "../../api/documentApi";
import Swal from 'sweetalert2'
import studentApi from "../../api/studentApi";

/**
 * Starter component
 */
export default {
	components: { Layout, PageHeader },
	data () {
		return {
			showDeleteModal: false,
			studentList: [],
			value1: null,
			status1: null,
			searchQuery: null,
			page: 1,
			perPage: 15,
			resultQuery: [],
			isLoadingList: false,
			// Modal + download state
			showSelectModal: false,
			showPreviewModal: false,
			selectedStudent: null,
			selectedDocType: 1,
			pdfUrl: null,
			isLoadingPdf: false,
			showListPreviewModal: false,
			listPdfUrl: null,
			isLoadingListPdf: false
		}
	},
	watch: {
		searchQuery (newVal) {
			if (newVal) {
				const search = newVal.toLowerCase();
				this.resultQuery = this.studentList.filter((data) => {
					return (
						data.nama.toLowerCase().includes(search)
					);
				});
			} else {
				this.resultQuery = this.studentList;
			}
		}
	},
	computed: {
		paginatedData () {
			const start = (this.page - 1) * this.perPage;
			return this.resultQuery?.slice(start, start + this.perPage);
		},
		showingFrom () {
			if (!this.resultQuery?.length) return 0;
			return (this.page - 1) * this.perPage + 1;
		},
		showingTo () {
			const to = this.page * this.perPage;
			return to > this.resultQuery?.length ? this.resultQuery.length : to;
		},
		totalEntries () {
			return this.resultQuery?.length ?? 0;
		}
	},
	mounted () {
		this.getStudentList();
	},
	methods: {
		async getStudentList () {
			this.isLoadingList = true;
			try {
				// gunakan endpoint list tanpa id
				const { data } = await studentApi.getAllStudent()
				const { data: studentList } = data;
				this.studentList = studentList;
				this.resultQuery = studentList;
			} catch (error) {
				console.error('Gagal memuat daftar siswa:', error);
				Swal.fire({
					title: 'Gagal memuat daftar siswa',
					text: error.response?.data?.message || 'Silakan coba lagi. ',
					icon: 'error',
					confirmButtonColor: '#556ee6'
				});
			} finally {
				this.isLoadingList = false;
			}
		},
		refreshData () {
			this.page = 1;
			this.getStudentList();
		},
		paginate (data) {
			const start = (this.page - 1) * this.perPage;
			const end = start + this.perPage;
			return data ? data.slice(start, end) : [];
		},

		printDokumen (siswa, jenisDokumen) {
			// Revoke previous blob URL if exists
			if (this.pdfUrl) {
				try { window.URL.revokeObjectURL(this.pdfUrl); } catch (e) { /* empty */ }
				this.pdfUrl = null;
			}
			// Download dokumen dari backend
			this.isLoadingPdf = true;
			documentApi.printDokumen({ id: siswa.id, documentId: jenisDokumen })
				.then(response => {
					const blob = new Blob([response.data], { type: 'application/pdf' });
					this.pdfUrl = window.URL.createObjectURL(blob);
					this.isLoadingPdf = false;
				})
				.catch(error => {
					console.error("Gagal mengunduh dokumen:", error);
					this.isLoadingPdf = false;
					Swal.fire({
						title: 'Gagal menampilkan dokumen',
						text: error.response?.data?.message || 'Terjadi kesalahan saat mengunduh dokumen.',
						icon: 'error',
						confirmButtonColor: '#556ee6'
					});
				});
		},
		async confirmDelete (id) {
			const result = await Swal.fire({
				title: 'Apakah Anda yakin?',
				text: "Data siswa akan dihapus secara permanen!",
				icon: 'warning',
				showCancelButton: true,
				confirmButtonColor: '#d33',
				cancelButtonColor: '#3085d6',
				confirmButtonText: 'Ya, hapus!',
				cancelButtonText: 'Batal'
			});
			if (result.isConfirmed) {
				this.deleteSiswa(id);
			}
		},
		async deleteSiswa (id) {
			try {
				await studentApi.deleteStudent(id);
				// Refresh data siswa setelah hapus
				this.getStudentList();

				Swal.fire({
					title: 'Berhasil!',
					text: 'Data siswa berhasil dihapus.',
					icon: 'success',
					confirmButtonColor: '#556ee6'
				});
			} catch (error) {
				console.error('Gagal hapus siswa:', error);
				Swal.fire({
					title: 'Gagal menghapus data siswa!',
					text: error.response?.data?.message || 'Terjadi kesalahan saat menghapus.',
					icon: 'error',
					confirmButtonColor: '#556ee6'
				});
			}
		},
		showPrintDialog (siswa) {
			this.selectedStudent = siswa;
			this.selectedDocType = 1;
			this.showSelectModal = true;
			// Clear previous PDF preview when opening selection
			if (this.pdfUrl) {
				try { window.URL.revokeObjectURL(this.pdfUrl); } catch (e) { /* empty */ }
				this.pdfUrl = null;
			}
		},
		startPreview () {
			// Close selection modal, open preview modal with loader
			this.showSelectModal = false;
			this.pdfUrl = null;
			this.showPreviewModal = true;
			this.isLoadingPdf = true;
			if (this.selectedStudent) {
				this.printDokumen(this.selectedStudent, this.selectedDocType);
			}
		},
		async previewListPdf () {
			if (this.isLoadingListPdf) {
				return;
			}
			// Reset previous preview resource
			if (this.listPdfUrl) {
				try { window.URL.revokeObjectURL(this.listPdfUrl); } catch (e) { /* empty */ }
				this.listPdfUrl = null;
			}
			this.showListPreviewModal = true;
			this.isLoadingListPdf = true;
			try {
				const response = await studentApi.downloadStudentListPdf();
				const blob = new Blob([response.data], { type: 'application/pdf' });
				this.listPdfUrl = window.URL.createObjectURL(blob);
			} catch (error) {
				console.error('Gagal menyiapkan preview daftar siswa:', error);
				this.showListPreviewModal = false;
				Swal.fire({
					title: 'Gagal menampilkan daftar siswa',
					text: error.response?.data?.message || 'Terjadi kesalahan saat mengambil file.',
					icon: 'error',
					confirmButtonColor: '#556ee6'
				});
			} finally {
				this.isLoadingListPdf = false;
			}
		},
		onSelectModalHide () {
			// Optional cleanup when selection modal hidden
		},
		onPreviewModalHide () {
			// Cleanup blob url when preview modal closed
			if (this.pdfUrl) {
				try { window.URL.revokeObjectURL(this.pdfUrl); } catch (e) { /* empty */ }
				this.pdfUrl = null;
			}
			this.isLoadingPdf = false;
			this.selectedStudent = null;
		},
		onListPreviewHide () {
			if (this.listPdfUrl) {
				try { window.URL.revokeObjectURL(this.listPdfUrl); } catch (e) { /* empty */ }
				this.listPdfUrl = null;
			}
			this.isLoadingListPdf = false;
		},
	}
};
</script>
<template>
	<Layout>
		<PageHeader :title="$t('menuitems.jobs.text')" />
		<BRow>
			<BCol lg="12">
				<BCard no-body>
					<BCardBody class="border-bottom">
						<div class="d-flex align-items-center">
							<BCardTitle class="mb-0 flex-grow-1">{{ $t('menuitems.jobs.list.job-list') }}</BCardTitle>

							<div class="flex-shrink-0">
								<BButton variant="soft-success" class="me-1" :disabled="isLoadingListPdf" @click="previewListPdf">
									<span v-if="isLoadingListPdf" class="spinner-border spinner-border-sm me-1" role="status" aria-hidden="true"></span>
									<i v-else class="mdi mdi-file-eye-outline me-1"></i>
									Preview PDF
								</BButton>
								<router-link :to="{ name: 'student-add' }" class="btn btn-primary me-1">Tambah Data Siswa
								</router-link>
								<BLink class="btn btn-light me-1" @click.prevent="refreshData">
									<i class="mdi mdi-refresh"></i>
								</BLink>
							</div>
						</div>
					</BCardBody>

					<BCardBody class="border-bottom">
						<BRow class="g-3">
							<BCol xxl="4" lg="6">
								<BFormInput type="text" class="form-control search" placeholder="Search for ..."
									v-model="searchQuery" />
							</BCol>
						</BRow>
					</BCardBody>

					<BCardBody>
						<!-- Loading indicator for list -->
						<div v-if="isLoadingList" class="d-flex align-items-center justify-content-center py-5">
							<BSpinner label="Loading..." class="me-2" />
							<span>Memuat data siswa...</span>
						</div>
						<div v-else class="table-responsive">
							<BTableSimple class="align-middle dt-responsive nowrap w-100 table-check" id="siswa-list">
								<BThead>
									<BTr>
										<BTh scope="col">No</BTh>
										<BTh scope="col">Nama</BTh>
										<BTh scope="col">Nama Kanji</BTh>
										<BTh scope="col">Nomor NIK</BTh>
										<BTh scope="col">Tanggal Lahir</BTh>
										<BTh scope="col">Jenis Kelamin</BTh>
										<BTh scope="col">Alamat Domisili</BTh>
										<BTh scope="col">PIC Asosiasi Penerima</BTh>
										<BTh scope="col">Nama Asosiasi Penerima</BTh>
										<BTh scope="col">Jenis Kerja</BTh>
										<BTh scope="col">Action</BTh>
									</BTr>
								</BThead>

								<BTbody>
									<BTr v-for="(siswa, index) in paginatedData" :key="siswa.id">
										<BTh scope="row">{{ index + 1 + ((page - 1) * perPage) }}</BTh>
										<BTd>{{ siswa.nama }}</BTd>
										<BTd>{{ siswa.nama_kanji }}</BTd>
										<BTd>{{ siswa.nomor_nik }}</BTd>
										<BTd>{{ siswa.tanggal_lahir }}</BTd>
										<BTd>{{ siswa.jenis_kelamin }}</BTd>
										<BTd>{{ siswa.alamat_domisili }}</BTd>
										<BTd>{{ siswa.pic_asosiasi_penerima }}</BTd>
										<BTd>{{ siswa.nama_asosiasi_penerima }}</BTd>
										<BTd>{{ siswa.jenis_kerja }}</BTd>
										<BTd>
											<ul class="list-unstyled hstack gap-1 mb-0">
												<li data-bs-toggle="tooltip" data-bs-placement="top" aria-label="View">
													<router-link :to="{ name: 'student-view', params: { id: siswa.id } }"
														class="btn btn-sm btn-soft-primary">
														<i class="mdi mdi-eye-outline"></i>
													</router-link>
												</li>

												<BButton size="sm" variant="soft-info" @click="showPrintDialog(siswa)">
													<i class="mdi mdi-printer"></i> Print
												</BButton>

												<li data-bs-toggle="tooltip" data-bs-placement="top" aria-label="Delete">
													<button class="btn btn-sm btn-soft-danger" @click="confirmDelete(siswa.id)">
														<i class="mdi mdi-delete-outline"></i>
													</button>
												</li>
											</ul>
										</BTd>
									</BTr>
								</BTbody>
							</BTableSimple>
						</div>

						<BRow v-if="!isLoadingList" class="justify-content-between align-items-center">
							<BCol class="col-auto me-auto">
								<p class="text-muted mb-0">
									Showing <b>{{ showingFrom }}</b> to <b>{{ showingTo }}</b> of <b>{{ totalEntries
									}}</b> entries
								</p>
							</BCol>
							<BCol class="col-auto">
								<BCard no-body class="d-inline-block ms-auto mb-0">
									<BCardBody class="p-2">
										<nav aria-label="Page navigation example" class="mb-0">
											<BPagination v-model="page" :total-rows="totalEntries" :per-page="perPage" align="end" pills />
										</nav>
									</BCardBody>
								</BCard>
							</BCol>
						</BRow>

						<!-- Modal 1: Pilih Dokumen -->
						<BModal v-model="showSelectModal" title="Pilih Dokumen" title-class="font-18" body-class="p-3" hide-footer
							@hidden="onSelectModalHide">
							<div class="mb-3">
								<label class="form-label">Pilih Dokumen</label>
								<BFormSelect v-model="selectedDocType" :options="[
									{ value: 1, text: 'Dokumen 1-3' },
									{ value: 2, text: 'Dokumen 1-3 (SBR)' },
									{ value: 3, text: 'Dokumen 1-20' },
									{ value: 4, text: 'Dokumen 1-20 (SBR)' },
									{ value: 5, text: 'Dokumen 1-21' },
									{ value: 6, text: 'Dokumen 1-21 (SBR)' },
									{ value: 7, text: 'Dokumen 1-39' },
								]" />
							</div>
							<div class="d-flex justify-content-end">
								<BButton variant="light" class="me-2" @click="showSelectModal = false">Tutup</BButton>
								<BButton variant="success" @click="startPreview">
									<i class="mdi mdi-printer me-1"></i>Tampilkan
								</BButton>
							</div>
						</BModal>

						<!-- Modal 2: Preview Dokumen (besar) -->
						<BModal v-model="showPreviewModal" size="xl" scrollable title="Preview Dokumen" title-class="font-18"
							body-class="p-0 position-relative" hide-footer @hidden="onPreviewModalHide">
							<div class="position-relative w-100" style="min-height: 75vh;">
								<!-- Loading overlay -->
								<div v-if="isLoadingPdf"
									class="position-absolute top-0 start-0 w-100 h-100 d-flex align-items-center justify-content-center bg-white bg-opacity-75">
									<BSpinner label="Loading..." class="me-2" />
									<span>Memuat dokumen...</span>
								</div>
								<!-- Iframe preview -->
								<iframe v-if="pdfUrl" :src="pdfUrl" style="width:100%; height:75vh; border:none;"></iframe>
							</div>
						</BModal>

						<!-- Modal 3: Preview Daftar Siswa -->
						<BModal v-model="showListPreviewModal" size="xl" scrollable title="Preview Daftar Siswa" title-class="font-18"
							body-class="p-0 position-relative" hide-footer @hidden="onListPreviewHide">
							<div class="position-relative w-100" style="min-height: 75vh;">
								<div v-if="isLoadingListPdf"
									class="position-absolute top-0 start-0 w-100 h-100 d-flex align-items-center justify-content-center bg-white bg-opacity-75">
									<BSpinner label="Loading..." class="me-2" />
									<span>Menyiapkan daftar siswa...</span>
								</div>
								<iframe v-if="listPdfUrl" :src="listPdfUrl" style="width:100%; height:75vh; border:none;"></iframe>
							</div>
						</BModal>
					</BCardBody>
				</BCard>
			</BCol>
		</BRow>
	</Layout>
</template>
