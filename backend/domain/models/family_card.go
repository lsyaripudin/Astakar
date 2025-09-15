package models

import "time"

type FamilyMember struct {
    ID                   int       `json:"id" db:"id"`
    FamilyCardID         int       `json:"-" db:"family_card_id"`
    NamaLengkap          string    `json:"nama_lengkap" db:"full_name"`
    NIK                  string    `json:"nik" db:"nik"`
    JenisKelamin         string    `json:"jenis_kelamin" db:"gender"`
    TempatLahir          string    `json:"tempat_lahir" db:"birth_place"`
    TanggalLahir         string    `json:"tanggal_lahir" db:"birth_date"`
    Agama                string    `json:"agama" db:"religion"`
    Pendidikan           string    `json:"pendidikan" db:"education"`
    Pekerjaan            string    `json:"pekerjaan" db:"occupation"`
    GolonganDarah        string    `json:"golongan_darah" db:"blood_type"`
    StatusPerkawinan     string    `json:"status_perkawinan" db:"marital_status"`
    StatusDalamRumahTangga string  `json:"status_dalam_rumah_tangga" db:"household_role"`
    Kewarganegaraan      string    `json:"kewarganegaraan" db:"citizenship"`
    NomorPaspor          string    `json:"nomor_paspor" db:"passport_number"`
    NomorKitasKitap      string    `json:"nomor_kitas_kitap" db:"kitas_kitap_number"`
    NamaAyah             string    `json:"nama_ayah" db:"father_name"`
    NamaIbu              string    `json:"nama_ibu" db:"mother_name"`
    CreatedAt            time.Time `json:"created_at" db:"created_at"`
}

type FamilyCard struct {
    ID                              int            `json:"id" db:"id"`
    TanggalPembuatanKK              string         `json:"tanggal_pembuatan_kk" db:"creation_date"`
    NamaKepalaBagianPengurusKK      string         `json:"nama_kepala_bagian_pengurus_kk" db:"kk_admin_head_name"`
    NipKepalaBagianPengurusKK       string         `json:"nip_kepala_bagian_pengurus_kk" db:"kk_admin_head_nip"`
    NomorKK                         string         `json:"nomor_kk" db:"kk_number"`
    NamaKepalaKeluarga              string         `json:"nama_kepala_keluarga" db:"family_head_name"`
    AlamatRumah                     string         `json:"alamat_rumah" db:"address"`
    RTRW                            string         `json:"rt_rw" db:"rt_rw"`
    DesaKelurahan                   string         `json:"desa_kelurahan" db:"village"`
    Kecamatan                       string         `json:"kecamatan" db:"district"`
    KabupatenKota                   string         `json:"kabupaten_kota" db:"city"`
    Provinsi                        string         `json:"provinsi" db:"province"`
    KodePos                         string         `json:"kode_pos" db:"postal_code"`
    CreatedAt                       time.Time      `json:"created_at" db:"created_at"`
    Anggota                         []FamilyMember `json:"anggota"`
    JumlahAnggota                   int            `json:"jumlah_anggota,omitempty"`
}
