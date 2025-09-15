package models

import (
	"strings"
	"time"
)

type DateOnly time.Time

func (d *DateOnly) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return err
	}
	*d = DateOnly(t)
	return nil
}

type Siswa struct {
	ID                          int       `json:"id" db:"id"`
	TanggalPembuatanDokumen     string    `json:"tanggal_pembuatan_dokumen" db:"tanggal_pembuatan_dokumen"`
	NamaAsosiasiPenerima        string    `json:"nama_asosiasi_penerima" db:"nama_asosiasi_penerima"`
	NamaAsosiasiPenerimaKanji   string    `json:"nama_asosiasi_penerima_kanji" db:"nama_asosiasi_penerima_kanji"`
	AlamatAsosiasiPenerimaKanji string    `json:"alamat_asosiasi_penerima_kanji" db:"alamat_asosiasi_penerima_kanji"`
	PicAsosiasiPenerima         string    `json:"pic_asosiasi_penerima" db:"pic_asosiasi_penerima"`
	NamaPerusahaan              string    `json:"nama_perusahaan" db:"nama_perusahaan"`
	NamaPerusahaanKanji         string    `json:"nama_perusahaan_kanji" db:"nama_perusahaan_kanji"`
	AlamatPerusahaan            string    `json:"alamat_perusahaan" db:"alamat_perusahaan"`
	AlamatPerusahaanKanji       string    `json:"alamat_perusahaan_kanji" db:"alamat_perusahaan_kanji"`
	JenisKerja                  string    `json:"jenis_kerja" db:"jenis_kerja"`
	JenisKerjaInggris           string    `json:"jenis_kerja_inggris" db:"jenis_kerja_inggris"`
	JenisKerjaKanji             string    `json:"jenis_kerja_kanji" db:"jenis_kerja_kanji"`
	Nama                        string    `json:"nama" db:"nama"`
	NamaKanji                   string    `json:"nama_kanji" db:"nama_kanji"`
	NomorNIK                    string    `json:"nomor_nik" db:"nomor_nik"`
	NomorPaspor                 string    `json:"nomor_paspor" db:"nomor_paspor"`
	JenisKelamin                string    `json:"jenis_kelamin" db:"jenis_kelamin"`
	JenisKelaminKanji           string    `json:"jenis_kelamin_kanji" db:"jenis_kelamin_kanji"`
	TempatLahir                 string    `json:"tempat_lahir" db:"tempat_lahir"`
	TanggalLahir                string    `json:"tanggal_lahir" db:"tanggal_lahir"`
	TanggalLahirKanji           string    `json:"tanggal_lahir_kanji" db:"tanggal_lahir_kanji"`
	Usia                        int       `json:"usia" db:"usia"`
	AlamatKTP                   string    `json:"alamat_ktp" db:"alamat_ktp"`
	AlamatDomisili              string    `json:"alamat_domisili" db:"alamat_domisili"`
	NomorTelepon                string    `json:"nomor_telepon" db:"nomor_telepon"`
	IDLine                      string    `json:"id_line" db:"id_line"`
	StatusPerkawinan            string    `json:"status_perkawinan" db:"status_perkawinan"`
	CreatedAt                   time.Time `json:"created_at" db:"created_at"`
	PendidikanSD                string    `json:"pendidikan_sd" db:"pendidikan_sd"`
	PendidikanSMP               string    `json:"pendidikan_smp" db:"pendidikan_smp"`
	PendidikanSMA               string    `json:"pendidikan_sma" db:"pendidikan_sma"`
	PendidikanKuliah            string    `json:"pendidikan_kuliah" db:"pendidikan_kuliah"`
	TanggalMulaiSD              string    `json:"tanggal_mulai_sd" db:"tanggal_mulai_sd"`
	TanggalMulaiSMP             string    `json:"tanggal_mulai_smp" db:"tanggal_mulai_smp"`
	TanggalMulaiSMA             string    `json:"tanggal_mulai_sma" db:"tanggal_mulai_sma"`
	TanggalMulaiKuliah          string    `json:"tanggal_mulai_kuliah" db:"tanggal_mulai_kuliah"`
	TanggalAkhirSD              string    `json:"tanggal_akhir_sd" db:"tanggal_akhir_sd"`
	TanggalAkhirSMP             string    `json:"tanggal_akhir_smp" db:"tanggal_akhir_smp"`
	TanggalAkhirSMA             string    `json:"tanggal_akhir_sma" db:"tanggal_akhir_sma"`
	TanggalAkhirKuliah          string    `json:"tanggal_akhir_kuliah" db:"tanggal_akhir_kuliah"`
	TanggalMulaiKerja1          string    `json:"tanggal_mulai_kerja1" db:"tanggal_mulai_kerja1"`
	TanggalMulaiKerja2          string    `json:"tanggal_mulai_kerja2" db:"tanggal_mulai_kerja2"`
	TanggalMulaiKerja3          string    `json:"tanggal_mulai_kerja3" db:"tanggal_mulai_kerja3"`
	TanggalMulaiKerja4          string    `json:"tanggal_mulai_kerja4" db:"tanggal_mulai_kerja4"`
	TanggalAkhirKerja1          string    `json:"tanggal_akhir_kerja1" db:"tanggal_akhir_kerja1"`
	TanggalAkhirKerja2          string    `json:"tanggal_akhir_kerja2" db:"tanggal_akhir_kerja2"`
	TanggalAkhirKerja3          string    `json:"tanggal_akhir_kerja3" db:"tanggal_akhir_kerja3"`
	TanggalAkhirKerja4          string    `json:"tanggal_akhir_kerja4" db:"tanggal_akhir_kerja4"`
	NamaPerusahaan1             string    `json:"nama_perusahaan1" db:"nama_perusahaan1"`
	NamaPerusahaan2             string    `json:"nama_perusahaan2" db:"nama_perusahaan2"`
	NamaPerusahaan3             string    `json:"nama_perusahaan3" db:"nama_perusahaan3"`
	NamaPerusahaan4             string    `json:"nama_perusahaan4" db:"nama_perusahaan4"`
	JenisPekerjaan1             string    `json:"jenis_pekerjaan1" db:"jenis_pekerjaan1"`
	JenisPekerjaan2             string    `json:"jenis_pekerjaan2" db:"jenis_pekerjaan2"`
	JenisPekerjaan3             string    `json:"jenis_pekerjaan3" db:"jenis_pekerjaan3"`
	JenisPekerjaan4             string    `json:"jenis_pekerjaan4" db:"jenis_pekerjaan4"`
}
