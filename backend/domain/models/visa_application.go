package models

import "time"

type VisaApplication struct {
    ID                    int       `json:"id" db:"id"`
    PhotoURL              string    `json:"pas_foto" db:"photo_url"`
    FirstName             string    `json:"nama_depan" db:"first_name"`
    LastName              string    `json:"nama_belakang" db:"last_name"`
    BirthDate             string    `json:"tanggal_lahir" db:"birth_date"`
    BirthPlace            string    `json:"tempat_lahir" db:"birth_place"`
    Gender                string    `json:"jenis_kelamin" db:"gender"`
    MaritalStatus         string    `json:"status_perkawinan" db:"marital_status"`
    Citizenship           string    `json:"kewarganegaraan" db:"citizenship"`
    NIK                   string    `json:"nomor_nik" db:"nik"`
    PassportType          string    `json:"tipe_paspor" db:"passport_type"`
    PassportNumber        string    `json:"nomor_paspor" db:"passport_number"`
    PassportIssuePlace    string    `json:"tempat_penerbitan_paspor" db:"passport_issue_place"`
    PassportIssueOffice   string    `json:"kantor_imigrasi_penerbitan_paspor" db:"passport_issue_office"`
    PassportIssueDate     string    `json:"tanggal_rilis_paspor" db:"passport_issue_date"`
    PassportExpiryDate    string    `json:"tanggal_habis_paspor" db:"passport_expiry_date"`
    PurposeToJapan        string    `json:"tujuan_ke_jepang" db:"purpose_to_japan"`
    StayDuration          string    `json:"durasi_tinggal_di_jepang" db:"stay_duration"`
    ArrivalDate           string    `json:"tanggal_sampai_di_jepang" db:"arrival_date"`
    DestinationAirport    string    `json:"bandara_tujuan" db:"destination_airport"`
    AirlineName           string    `json:"nama_pesawat" db:"airline_name"`
    StayAddressJapan      string    `json:"tempat_tinggal_di_jepang" db:"stay_address_japan"`
    KumiaiName            string    `json:"nama_kumiai" db:"kumiai_name"`
    KumiaiPhone           string    `json:"nomor_telpon_kumiai" db:"kumiai_phone"`
    KumiaiAddress         string    `json:"alamat_kumiai" db:"kumiai_address"`
    KTPAddress            string    `json:"alamat_ktp" db:"ktp_address"`
    Phone                 string    `json:"nomor_telp_hp" db:"phone"`
    Email                 string    `json:"email" db:"email"`
    LPKName               string    `json:"nama_lpk" db:"lpk_name"`
    LPKPhone              string    `json:"nomor_telp_hp_lpk" db:"lpk_phone"`
    LPKAddress            string    `json:"alamat_lpk" db:"lpk_address"`
    CreatedAt             time.Time `json:"created_at" db:"created_at"`
}

