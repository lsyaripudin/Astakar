<script>
import Layout from "../../layouts/main";
import PageHeader from "@/components/page-header";
import { textualInputsLeftSide } from './elementsLeftSide'
import Swal from 'sweetalert2'
import "flatpickr/dist/flatpickr.css";
import flatPickr from "vue-flatpickr-component";
import studentApi from "../../api/studentApi";

export default {
	components: { Layout, PageHeader, flatPickr },
	data () {
  return {
    defaultDateConfig: {
      enableTime: false,
      dateFormat: "Y-m-d",
      altInput: true,
      altFormat: "d/m/Y",
    },
    dateTimeConfig: {
      enableTime: true,
      dateFormat: "d/m/Y H:i",
      time_24hr: true,
    },
    isOpenInformasiPribadi: true,
    isOpenInformasiPekerjaan: true,
    isOpenRiwayatPendidikan: true,
    isOpenRiwayatKerja: true,
    isOpenInformasiAsosiasi: true,
    isNew: true,
    showErrorModal: false,
    textualInputsLeftSide,
    errorMessage: "",
    siswa: {
      nama: '',
      nama_kanji: '',
      nomor_nik: '',
      jenis_kelamin: '',
      tempat_lahir: '',
      nomor_paspor: '',
      usia: 0,
      alamat_ktp: '',
      alamat_domisili: '',
      jenis_kelamin_kanji: '',
      tanggal_lahir: '',
      nomor_telepon: '',
      id_line: '',
      nama_asosiasi_penerima: '',
      nama_asosiasi_penerima_kanji: '',
      alamat_asosiasi_penerima_kanji: '',
      pic_asosiasi_penerima: '',
      nama_perusahaan: '',
      nama_perusahaan_kanji: '',
      alamat_perusahaan: '',
      alamat_perusahaan_kanji: '',
      jenis_kerja: '',
      jenis_kerja_inggris: '',
      jenis_kerja_kanji: '',
      pendidikan_sd: '',
      pendidikan_smp: '',
      pendidikan_sma: '',
      pendidikan_kuliah: '',
      tanggal_mulai_sd: '',
      tanggal_mulai_smp: '',
      tanggal_mulai_sma: '',
      tanggal_mulai_kuliah: '',
      tanggal_akhir_sd: '',
      tanggal_akhir_smp: '',
      tanggal_akhir_sma: '',
      tanggal_akhir_kuliah: '',
      tanggal_mulai_kerja1: '',
      tanggal_mulai_kerja2: '',
      tanggal_mulai_kerja3: '',
      tanggal_mulai_kerja4: '',
      tanggal_akhir_kerja1: '',
      tanggal_akhir_kerja2: '',
      tanggal_akhir_kerja3: '',
      tanggal_akhir_kerja4: '',
      nama_perusahaan1: '',
      nama_perusahaan2: '',
      nama_perusahaan3: '',
      nama_perusahaan4: '',
      jenis_pekerjaan1: '',
      jenis_pekerjaan2: '',
      jenis_pekerjaan3: '',
      jenis_pekerjaan4: '',
    },
    loading: true
  };
},

watch: {
  "siswa.tanggal_lahir"(newVal) {
    if (newVal) {
      const today = new Date();
      const birthDate = new Date(newVal);
      let age = today.getFullYear() - birthDate.getFullYear();
      const m = today.getMonth() - birthDate.getMonth();

      if (m < 0 || (m === 0 && today.getDate() < birthDate.getDate())) {
        age--;
      }

      this.siswa.usia = age;
    } else {
      this.siswa.usia = 0;
    }
  }
},
	methods: {
		formatTanggalIndonesia (datetime) {
			if (!datetime) return "-";
			const date = new Date(datetime);
			const tanggal = new Intl.DateTimeFormat("id-ID", {
				day: "numeric",
				month: "long",
				year: "numeric",
				timeZone: "Asia/Jakarta",
			}).format(date);
			const jam = new Intl.DateTimeFormat("id-ID", {
				hour: "2-digit",
				minute: "2-digit",
				timeZone: "Asia/Jakarta",
				hour12: false
			}).format(date);
			return `${tanggal} ${jam} WIB`;
		},
		async save () {
			this.errorMessage = "";
			this.textualInputsLeftSide.forEach(field => {
				this.siswa[field.for] = field.value;
			});
			try {
				if (this.isNew) {
					try {
						const res = await studentApi.addStudent(this.siswa)
						if (res.data.resultCode == "00") {
							await Swal.fire({
								title: "Sukses!",
								text: "Data siswa berhasil disimpan.",
								icon: "success",
								confirmButtonColor: "#556ee6",
							});

							this.$router.push("/academic/student-list");
						}
					} catch (err) {
						this.errorMessage = err.response?.data?.message || "Terjadi kesalahan saat menyimpan.";

						Swal.fire({
							title: "Gagal menyimpan data siswa!",
							text: this.errorMessage,
							icon: "error",
							confirmButtonColor: "#556ee6",
						});
					}
				} else {
					try {
						const res = await studentApi.updateStudent(this.$route.params.id, this.siswa)
						if (res.data.resultCode == "00") {
							await Swal.fire({
								title: "Sukses!",
								text: "Data siswa berhasil disimpan.",
								icon: "success",
								confirmButtonColor: "#556ee6",
							});
						}
					} catch (err) {
						this.errorMessage = err.response?.data?.message || "Terjadi kesalahan saat menyimpan.";

						Swal.fire({
							title: "Gagal menyimpan data siswa!",
							text: this.errorMessage,
							icon: "error",
							confirmButtonColor: "#556ee6",
						});
					}
				}
			} catch (err) {
				console.error("Gagal simpan siswa:", err);
				this.errorMessage = err.response?.data?.message || "Terjadi kesalahan saat menyimpan data siswa.";
			}
		}
	},
	async mounted () {
		const id = this.$route.params.id;
		if (!id) {
			this.isNew = true;

			const now = new Date().toISOString();
			this.siswa.created_at = now;

			// Set juga ke textualInputsLeftSide yang for = 'created_at'
			const createdAtField = this.textualInputsLeftSide.find(f => f.for === 'created_at');
			if (createdAtField) {
				createdAtField.value = now;
			}

			this.loading = false;
			return;
		}
		this.isNew = false;
		try {
			const response = await studentApi.getStudent(id);
			this.siswa = { ...this.siswa, ...response.data.data };
			this.textualInputsLeftSide.forEach(field => {
				if (this.siswa[field.for] !== undefined) {
					if (field.type === 'date' && this.siswa[field.for]) {
						const dateObj = new Date(this.siswa[field.for]);
						field.value = dateObj.toISOString().split('T')[0];
					} else {
						field.value = this.siswa[field.for];
					}
				}
			});
		} catch (err) {
			console.error(err);
			this.errorMessage = "Gagal memuat data siswa.";
		} finally {
			this.loading = false;
		}
	}
};
</script>

<template>
	<Layout>
		<BCard>
			<div class="d-flex justify-content-between align-items-center">
				<!-- Judul -->
				<PageHeader :title="isNew ? 'Tambah Siswa' : 'Edit Siswa'" />
				<!-- Tombol Aksi -->
				<div class="d-flex gap-2">
					<form @submit.prevent="save" id="siswaForm">
						<!-- input-input di sini -->
						<button type="submit" class="btn btn-primary">Simpan</button>
					</form>
					<router-link :to="{ name: 'student-list' }" class="btn btn-secondary">
						Batal
					</router-link>
				</div>
			</div>
		</BCard>

		<div v-if="loading" class="d-flex align-items-center justify-content-center py-5">
			<BSpinner label="Loading..." class="me-2" />
			<span>Memuat data siswa...</span>
		</div>
		<div v-else>
			<BRow>
				<!-- left area -->
				<BCol xl="3">
					<BCard no-body>
						<BCardBody>
							<BFormGroup v-for="(textualInputLeftSide, index) in textualInputsLeftSide"
								:key="'textual-inputs-' + index" class="mb-3" :id="textualInputLeftSide.id" label-cols-lg="4"
								:label="textualInputLeftSide.label" :label-for="textualInputLeftSide.for">
								<template v-if="textualInputLeftSide.type === 'flatpickr'">
									<!-- <flat-pickr v-model="textualInputLeftSide.value"
										:config="textualInputLeftSide.for === 'created_at' ? dateTimeConfig : defaultDateConfig"
										class="form-control" :readonly="textualInputLeftSide.readonly || false"
										:style="textualInputLeftSide.readonly ? 'background-color:#e9ecef; color:#6c757d;' : ''" /> -->
								</template>

								<template v-else-if="textualInputLeftSide.readonly">
									<BFormInput :id="textualInputLeftSide.for" :value="formatTanggalIndonesia(textualInputLeftSide.value)"
										readonly :style="'background-color:#e9ecef; color:#6c757d;'" />
								</template>

								<template v-else>
									<BFormInput :id="textualInputLeftSide.for" v-model="textualInputLeftSide.value"
										:type="textualInputLeftSide.type" />
								</template>
							</BFormGroup>
						</BCardBody>
					</BCard>
				</BCol>

				<BCol xl="9">
					<BCard>
						<BTabs content-class="crypto-buy-sell-nav-content p-4" nav-class="nav-tabs-custom">
							<BTab title="Informasi Umum" active>
								<!-- Group 1 -->
								<div class="custom-accordion">
									<div class="text-body fw-medium py-1 d-flex align-items-center" role="button"
										@click="isOpenInformasiPribadi = !isOpenInformasiPribadi" :aria-expanded="isOpenInformasiPribadi"
										aria-controls="categories-collapse">
										<i class="mdi mdi-folder font-size-16 text-warning me-2"></i>
										<span>Informasi Pribadi</span>
										<i :class="[
											'mdi ms-2', // jarak kecil dari teks
											isOpenInformasiPribadi ? 'mdi-chevron-up' : 'mdi-chevron-down'
										]"></i>
									</div>
									<BCollapse v-model="isOpenInformasiPribadi" id="categories-collapse">
										<BCard class="border-0 shadow-none ps-2 mb-0 pt-3" no-body>
											<!-- tambahkan pt-3 -->
											<BForm>
												<BRow>
													<!-- Sisi Kiri -->
													<BCol lg="6">
														<div class="mb-4">
														<h5 class="font-size-14">Jenis Kelamin</h5>
														<b-form-select v-model="siswa.jenis_kelamin" :options="[
															{ value: 'Laki - Laki', text: 'Laki - Laki' },
															{ value: 'Perempuan', text: 'Perempuan' }
														]" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tempat Lahir</h5>
															<BFormInput v-model="siswa.tempat_lahir" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Nomor Paspor</h5>
															<BFormInput v-model="siswa.nomor_paspor" />
														</div>
														<!-- <div class="mb-4">
															<h5 class="font-size-14">Usia</h5>
															<BFormInput v-model.number="siswa.usia" type="number" readonly />
														</div> -->
														<div class="mb-4">
															<h5 class="font-size-14">Alamat KTP</h5>
															<BFormInput v-model="siswa.alamat_ktp" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Pembuatan Dokumen</h5>
															<flat-pickr v-model="siswa.tanggal_pembuatan_dokumen" :config="defaultDateConfig"
																class="form-control" placeholder="Select date">
															</flat-pickr>
														</div>
													</BCol>

													<!-- Sisi Kanan -->
													<BCol lg="6">
														<div class="mb-4">
															<h5 class="font-size-14">Jenis Kelamin Kanji</h5>
															<b-form-select v-model="siswa.jenis_kelamin_kanji" :options="[
															{ value: '男性', text: '男性' },
															{ value: '女性', text: '女性' }
														]" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Lahir</h5>
															<flat-pickr 
															v-model="siswa.tanggal_lahir" 
															:config="defaultDateConfig" 
															class="form-control"
															placeholder="Select date"
															/>
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Nomor Telepon</h5>
															<BFormInput v-model="siswa.nomor_telepon" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">ID Line</h5>
															<BFormInput v-model="siswa.id_line" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Alamat Domisili</h5>
															<BFormInput v-model="siswa.alamat_domisili" />
														</div>
													</BCol>
												</BRow>
											</BForm>
										</BCard>
									</BCollapse>
								</div>


								<div class="custom-accordion">
									<div class="text-body fw-medium py-1 d-flex align-items-center" role="button"
										@click="isOpenRiwayatPendidikan = !isOpenRiwayatPendidikan" :aria-expanded="isOpenRiwayatPendidikan"
										aria-controls="categories-collapse">
										<i class="mdi mdi-folder font-size-16 text-warning me-2"></i>
										<span>Riwayat Pendidikan</span>
										<i :class="[
											'mdi ms-2', // jarak kecil dari teks
											isOpenRiwayatPendidikan ? 'mdi-chevron-up' : 'mdi-chevron-down'
										]"></i>
									</div>
									<BCollapse v-model="isOpenRiwayatPendidikan" id="categories-collapse">
										<BCard class="border-0 shadow-none ps-2 mb-0 pt-3" no-body>
											<!-- tambahkan pt-3 -->
											<BForm>
												<BRow>
													<!-- Sisi Kiri -->
													<BCol lg="4">
														<div class="mb-4">
															<h5 class="font-size-14">Pendidikan SD</h5>
															<BFormInput v-model="siswa.pendidikan_sd" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Pendidikan SMP</h5>
															<BFormInput v-model="siswa.pendidikan_smp" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Pendidikan SMA</h5>
															<BFormInput v-model="siswa.pendidikan_sma" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Pendidikan Kuliah</h5>
															<BFormInput v-model="siswa.pendidikan_kuliah" />
														</div>
													</BCol>

													<!-- Sisi Kanan -->
													<BCol lg="4">
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Masuk SD</h5>
															<BFormInput v-model="siswa.tanggal_mulai_sd" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Masuk SMP</h5>
															<BFormInput v-model="siswa.tanggal_mulai_smp" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Masuk SMA</h5>
															<BFormInput v-model="siswa.tanggal_mulai_sma" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Masuk Kuliah</h5>
															<BFormInput v-model="siswa.tanggal_mulai_kuliah" />
														</div>
													</BCol>

													<BCol lg="4">
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Lulus SD</h5>
															<BFormInput v-model="siswa.tanggal_akhir_sd" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Lulus SMP</h5>
															<BFormInput v-model="siswa.tanggal_akhir_smp" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Lulus SMA</h5>
															<BFormInput v-model="siswa.tanggal_akhir_sma" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Lulus Kuliah</h5>
															<BFormInput v-model="siswa.tanggal_akhir_kuliah" />
														</div>
													</BCol>
												</BRow>
											</BForm>
										</BCard>
									</BCollapse>
								</div>

								<div class="custom-accordion">
									<div class="text-body fw-medium py-1 d-flex align-items-center" role="button"
										@click="isOpenRiwayatKerja = !isOpenRiwayatKerja" :aria-expanded="isOpenRiwayatKerja"
										aria-controls="categories-collapse">
										<i class="mdi mdi-folder font-size-16 text-warning me-2"></i>
										<span>Riwayat Kerja</span>
										<i :class="[
											'mdi ms-2', // jarak kecil dari teks
											isOpenRiwayatKerja ? 'mdi-chevron-up' : 'mdi-chevron-down'
										]"></i>
									</div>
									<BCollapse v-model="isOpenRiwayatKerja" id="categories-collapse">
										<BCard class="border-0 shadow-none ps-2 mb-0 pt-3" no-body>
											<!-- tambahkan pt-3 -->
											<BForm>
												<BRow>
													<!-- Sisi Kiri -->
													<BCol lg="3">
														<div class="mb-4">
															<h5 class="font-size-14">Pekerjaan 1</h5>
															<BFormInput v-model="siswa.nama_perusahaan1" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Pekerjaan 2</h5>
															<BFormInput v-model="siswa.nama_perusahaan2" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Pekerjaan 3</h5>
															<BFormInput v-model="siswa.nama_perusahaan3" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Pekerjaan 4</h5>
															<BFormInput v-model="siswa.nama_perusahaan4" />
														</div>
													</BCol>
													<BCol lg="3">
														<div class="mb-4">
															<h5 class="font-size-14">Jenis Pekerjaan 1</h5>
															<BFormInput v-model="siswa.jenis_pekerjaan1" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Jenis Pekerjaan 2</h5>
															<BFormInput v-model="siswa.jenis_pekerjaan2" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Jenis Pekerjaan 3</h5>
															<BFormInput v-model="siswa.jenis_pekerjaan3" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Jenis Pekerjaan 4</h5>
															<BFormInput v-model="siswa.jenis_pekerjaan4" />
														</div>
													</BCol>

													<!-- Sisi Kanan -->
													<BCol lg="3">
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Masuk Kerja</h5>
															<BFormInput v-model="siswa.tanggal_mulai_kerja1" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Masuk Kerja</h5>
															<BFormInput v-model="siswa.tanggal_mulai_kerja2" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Masuk Kerja</h5>
															<BFormInput v-model="siswa.tanggal_mulai_kerja3" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Masuk Kerja</h5>
															<BFormInput v-model="siswa.tanggal_mulai_kerja4" />
														</div>
													</BCol>

													<BCol lg="3">
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Akhir Kerja</h5>
															<BFormInput v-model="siswa.tanggal_akhir_kerja1" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Akhir Kerja</h5>
															<BFormInput v-model="siswa.tanggal_akhir_kerja2" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Akhir Kerja</h5>
															<BFormInput v-model="siswa.tanggal_akhir_kerja3" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Tanggal Akhir Kerja</h5>
															<BFormInput v-model="siswa.tanggal_akhir_kerja4" />
														</div>
													</BCol>
												</BRow>
											</BForm>
										</BCard>
									</BCollapse>
								</div>

								<!-- Group 2 -->
								<div class="custom-accordion">
									<div class="text-body fw-medium py-1 d-flex align-items-center" role="button"
										@click="isOpenInformasiAsosiasi = !isOpenInformasiAsosiasi" :aria-expanded="isOpenInformasiAsosiasi"
										aria-controls="categories-collapse">
										<i class="mdi mdi-folder font-size-16 text-warning me-2"></i>
										<span>Informasi Asosiasi</span>
										<i :class="[
											'mdi ms-2', // jarak kecil dari teks
											isOpenInformasiAsosiasi ? 'mdi-chevron-up' : 'mdi-chevron-down'
										]"></i>
									</div>
									<BCollapse v-model="isOpenInformasiAsosiasi" id="categories-collapse">
										<BCard class="border-0 shadow-none ps-2 mb-0 pt-3" no-body>
											<!-- tambahkan pt-3 -->
											<BForm>
												<BRow>
													<!-- Sisi Kiri -->
													<BCol lg="6">
														<div>
															<div class="mb-4">
																<h5 class="font-size-14">Nama Asosiasi Penerima</h5>
																<BFormInput v-model="siswa.nama_asosiasi_penerima" />
															</div>
															<div class="mb-4">
																<h5 class="font-size-14">Nama Asosiasi Penerima
																	Kanji</h5>
																<BFormInput v-model="siswa.nama_asosiasi_penerima_kanji" />
															</div>
															<div class="mb-4">
																<h5 class="font-size-14">Alamat Asosiasi Penerima
																	Kanji</h5>
																<BFormInput v-model="siswa.alamat_asosiasi_penerima_kanji" />
															</div>
															<div class="mb-4">
																<h5 class="font-size-14">PIC Asosiasi Penerima</h5>
																<BFormInput v-model="siswa.pic_asosiasi_penerima" />
															</div>
														</div>
													</BCol>

													<!-- Sisi Kanan -->
													<BCol lg="6">
														<div>
															<div class="mb-4">
																<h5 class="font-size-14">Nama Perusahaan</h5>
																<BFormInput v-model="siswa.nama_perusahaan" />
															</div>
															<div class="mb-4">
																<h5 class="font-size-14">Nama Perusahaan Kanji</h5>
																<BFormInput v-model="siswa.nama_perusahaan_kanji" />
															</div>
															<div class="mb-4">
																<h5 class="font-size-14">Alamat Perusahaan</h5>
																<BFormInput v-model="siswa.alamat_perusahaan" />
															</div>
															<div class="mb-4">
																<h5 class="font-size-14">Alamat Perusahaan Kanji
																</h5>
																<BFormInput v-model="siswa.alamat_perusahaan_kanji" />
															</div>
														</div>
													</BCol>
												</BRow>
											</BForm>
										</BCard>
									</BCollapse>
								</div>

								<!-- Group 3 -->
								<div class="custom-accordion">
									<div class="text-body fw-medium py-1 d-flex align-items-center" role="button"
										@click="isOpenInformasiPekerjaan = !isOpenInformasiPekerjaan"
										:aria-expanded="isOpenInformasiPekerjaan" aria-controls="categories-collapse">
										<i class="mdi mdi-folder font-size-16 text-warning me-2"></i>
										<span>Informasi Pekerjaan</span>
										<i :class="[
											'mdi ms-2', // jarak kecil dari teks
											isOpenInformasiPekerjaan ? 'mdi-chevron-up' : 'mdi-chevron-down'
										]"></i>
									</div>
									<BCollapse v-model="isOpenInformasiPekerjaan" id="categories-collapse">
										<BCard class="border-0 shadow-none ps-2 mb-0 pt-3" no-body>
											<!-- tambahkan pt-3 -->
											<BForm>
												<BRow>
													<!-- Sisi Kiri -->
													<BCol lg="6">
														<div class="mb-4">
															<h5 class="font-size-14">Jenis Kerja</h5>
															<BFormInput v-model="siswa.jenis_kerja" />
														</div>
														<div class="mb-4">
															<h5 class="font-size-14">Jenis Kerja Inggris</h5>
															<BFormInput v-model="siswa.jenis_kerja_inggris" />
														</div>
													</BCol>

													<!-- Sisi Kanan -->
													<BCol lg="6">
														<div>
															<div class="mb-4">
																<h5 class="font-size-14">Jenis Kerja Kanji</h5>
																<BFormInput v-model="siswa.jenis_kerja_kanji" />
															</div>
														</div>
													</BCol>
												</BRow>
											</BForm>
										</BCard>
									</BCollapse>
								</div>
							</BTab>
							<BTab title="Attachment">
								<BForm>
									<div class="mb-2">
										<label>Currency :</label>

										<BRow>
											<BCol xl="2" sm="4" v-for="item in currencyOptions" :key="item.id">
												<div class="mb-3">
													<label class="card-radio-label mb-2">
														<input type="radio" :name="item.radioName" :id="item.radioId" class="card-radio-input"
															:checked="item.checked" />

														<div class="card-radio">
															<div>
																<i :class="item.iconClass"></i>
																<span>{{ item.currencyName }}</span>
															</div>
														</div>
													</label>

													<div>
														<p class="text-muted mb-1">Current price :</p>
														<h5 class="font-size-16">{{ item.currentPrice }}</h5>
													</div>
												</div>
											</BCol>
										</BRow>
									</div>

									<div class="mb-3">
										<label>Email :</label>
										<input type="email" class="form-control" />
									</div>

									<div class="mb-3">
										<label>Add value :</label>

										<BRow>
											<BCol sm="6">
												<div class="input-group mb-2 currency-value">
													<div class="input-group-prepend">
														<span class="input-group-text">Crypto value</span>
													</div>
													<input type="text" class="form-control" />
												</div>
											</BCol>

											<BCol sm="6">
												<div class="input-group mb-2">
													<input type="text" class="form-control text-sm-right" />

													<div class="input-group-append">
														<span class="input-group-text">USD Amount</span>
													</div>
												</div>
											</BCol>
										</BRow>
									</div>

									<div class="mb-3">
										<label>Wallet Address :</label>
										<input type="text" class="form-control" />
									</div>
									<div class="text-center mt-4">
										<BButton variant="danger">Sell Crypto currency</BButton>
									</div>
								</BForm>
							</BTab>
						</BTabs>
					</BCard>
				</BCol>
			</BRow>
		</div>
	</Layout>
</template>
