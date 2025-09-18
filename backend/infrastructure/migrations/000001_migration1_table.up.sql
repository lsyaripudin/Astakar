CREATE TABLE roles (
    id INT PRIMARY KEY IDENTITY(1,1),
    name NVARCHAR(50) NOT NULL UNIQUE
);

CREATE TABLE users (
    id INT PRIMARY KEY IDENTITY(1,1),
    name NVARCHAR(100) NOT NULL,
    username NVARCHAR(100) NOT NULL,
    email NVARCHAR(255) NOT NULL,
    password NVARCHAR(255) NOT NULL,
    role_id INT NOT NULL DEFAULT 2,
    created_at DATETIME2 DEFAULT SYSDATETIME(),
    updated_at DATETIME2 DEFAULT SYSDATETIME(),
    CONSTRAINT fk_users_role FOREIGN KEY (role_id) REFERENCES roles(id)
);

CREATE TABLE siswa (
    id INT PRIMARY KEY IDENTITY(1,1),

    tanggal_pembuatan_dokumen DATE NOT NULL,
    nama_asosiasi_penerima NVARCHAR(200) NOT NULL,
    nama_asosiasi_penerima_kanji NVARCHAR(200),
    alamat_asosiasi_penerima_kanji NVARCHAR(300),
    pic_asosiasi_penerima NVARCHAR(150),

    nama_perusahaan NVARCHAR(200) NOT NULL,
    nama_perusahaan_kanji NVARCHAR(200),
    alamat_perusahaan NVARCHAR(300),
    alamat_perusahaan_kanji NVARCHAR(300),

    jenis_kerja NVARCHAR(100) NOT NULL,
    jenis_kerja_inggris NVARCHAR(100),
    jenis_kerja_kanji NVARCHAR(100),

    nama NVARCHAR(150) NOT NULL,
    nama_kanji NVARCHAR(150),
    nomor_nik NVARCHAR(20),
    nomor_paspor NVARCHAR(20),
    jenis_kelamin NVARCHAR(20),
    jenis_kelamin_kanji NVARCHAR(20),
    tempat_lahir NVARCHAR(100),
    tanggal_lahir DATE,
    tanggal_lahir_kanji NVARCHAR(50),
    usia INT,

    alamat_ktp NVARCHAR(300),
    alamat_domisili NVARCHAR(300),
    nomor_telepon NVARCHAR(20),
    id_line NVARCHAR(50),
    status_perkawinan NVARCHAR(50),
    created_at DATETIME2 DEFAULT SYSDATETIME(),
    
    pendidikan_sd NVARCHAR(100),
    pendidikan_smp NVARCHAR(100),
    pendidikan_sma NVARCHAR(100),
    pendidikan_kuliah NVARCHAR(100),
    tanggal_mulai_sd NVARCHAR(100),
    tanggal_mulai_smp NVARCHAR(100),
    tanggal_mulai_sma NVARCHAR(100),
    tanggal_mulai_kuliah NVARCHAR(100),
    tanggal_akhir_sd NVARCHAR(100),
    tanggal_akhir_smp NVARCHAR(100),
    tanggal_akhir_sma NVARCHAR(100),
    tanggal_akhir_kuliah NVARCHAR(100),
    tanggal_mulai_kerja1 NVARCHAR(100),
    tanggal_mulai_kerja2 NVARCHAR(100),
    tanggal_mulai_kerja3 NVARCHAR(100),
    tanggal_mulai_kerja4 NVARCHAR(100),
    tanggal_akhir_kerja1 NVARCHAR(100),
    tanggal_akhir_kerja2 NVARCHAR(100),
    tanggal_akhir_kerja3 NVARCHAR(100),
    tanggal_akhir_kerja4 NVARCHAR(100),
    nama_perusahaan1 NVARCHAR(100),
    nama_perusahaan2 NVARCHAR(100),
    nama_perusahaan3 NVARCHAR(100),
    nama_perusahaan4 NVARCHAR(100),
    jenis_pekerjaan1 NVARCHAR(100),
    jenis_pekerjaan2 NVARCHAR(100),
    jenis_pekerjaan3 NVARCHAR(100),
    jenis_pekerjaan4 NVARCHAR(100)
);

INSERT INTO roles (name) VALUES 
('System administrators'),
('All employees');

INSERT INTO users (name, username, email, password, role_id, created_at)
VALUES 
('Administrator', 'admin', 'admin@example.com', '$2a$10$UBBhm00/TYiXWcVjButJROW0MhzPtwEhiITDotkCdsAQkgDFP5xmq', 1, SYSDATETIME());

CREATE TABLE status_cv (
    id INT PRIMARY KEY IDENTITY(1,1),
    kode NVARCHAR(20) NOT NULL UNIQUE, -- contoh: 'belum', 'sudah'
    keterangan NVARCHAR(100) NOT NULL  -- contoh: 'Belum Upload CV'
);


INSERT INTO status_cv (kode, keterangan) VALUES 
('belum', 'Belum Upload CV'),
('sudah', 'Sudah Upload CV');


CREATE TABLE status_interview (
    id INT PRIMARY KEY IDENTITY(1,1),
    kode NVARCHAR(20) NOT NULL UNIQUE, -- contoh: 'belum', 'lolos', 'tidak_lolos'
    keterangan NVARCHAR(100) NOT NULL
);

INSERT INTO status_interview (kode, keterangan) VALUES 
('belum', 'Belum Diwawancara'),
('lolos', 'Lolos Interview'),
('tidak_lolos', 'Tidak Lolos Interview');

CREATE TABLE status_rekruitasi (
    id INT PRIMARY KEY IDENTITY(1,1),
    kode NVARCHAR(50) NOT NULL UNIQUE, -- contoh: 'belum_cv', 'menunggu_interview', dll.
    keterangan NVARCHAR(100) NOT NULL
);

INSERT INTO status_rekruitasi (kode, keterangan) VALUES 
('belum_cv', 'Belum Upload CV'),
('menunggu_interview', 'Menunggu Interview'),
('lolos_interview', 'Lolos Interview'),
('tidak_lolos_interview', 'Tidak Lolos Interview'),
('lengkapi_dokumen', 'Lengkapi Dokumen Pribadi'),
('selesai_rekruitasi', 'Selesai Rekruitasi');

CREATE TABLE calon_siswa (
    id INT PRIMARY KEY IDENTITY(1,1),
    nama_lengkap NVARCHAR(100) NOT NULL,
    tanggal_lahir DATETIME2 NULL,
    nomor_hp NVARCHAR(20) NULL,
    email NVARCHAR(255) NULL,
    status_cv_id INT NULL,
    status_interview_id INT NULL,
    jadwal_interview DATETIME2 NULL,
    dokumen_pribadi_lengkap BIT DEFAULT 0,
    status_rekruitasi_id INT NULL,
    catatan NVARCHAR(MAX) NULL,
    user_id INT NOT NULL,
    created_at DATETIME2 DEFAULT SYSDATETIME(),
    CONSTRAINT fk_calon_siswa_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_calon_siswa_status_cv FOREIGN KEY (status_cv_id) REFERENCES status_cv(id),
    CONSTRAINT fk_calon_siswa_status_interview FOREIGN KEY (status_interview_id) REFERENCES status_interview(id),
    CONSTRAINT fk_calon_siswa_status_rekruitasi FOREIGN KEY (status_rekruitasi_id) REFERENCES status_rekruitasi(id)
);

