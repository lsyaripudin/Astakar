-- Family cards (KK) and members tables
CREATE TABLE family_cards (
    id INT PRIMARY KEY IDENTITY(1,1),
    creation_date DATE NOT NULL,
    kk_admin_head_name NVARCHAR(255) NULL,
    kk_admin_head_nip NVARCHAR(100) NULL,
    kk_number NVARCHAR(100) NOT NULL UNIQUE,
    family_head_name NVARCHAR(255) NOT NULL,
    address NVARCHAR(500) NULL,
    rt_rw NVARCHAR(50) NULL,
    village NVARCHAR(150) NULL,
    district NVARCHAR(150) NULL,
    city NVARCHAR(150) NULL,
    province NVARCHAR(150) NULL,
    postal_code NVARCHAR(20) NULL,
    created_at DATETIME NOT NULL DEFAULT GETDATE()
);

CREATE TABLE family_members (
    id INT PRIMARY KEY IDENTITY(1,1),
    family_card_id INT NOT NULL,
    full_name NVARCHAR(255) NOT NULL,
    nik NVARCHAR(50) NULL,
    gender_kanji NVARCHAR(50) NULL,
    birth_place NVARCHAR(150) NULL,
    birth_date DATE NULL,
    religion NVARCHAR(50) NULL,
    education NVARCHAR(100) NULL,
    occupation NVARCHAR(100) NULL,
    blood_type NVARCHAR(5) NULL,
    marital_status NVARCHAR(50) NULL,
    household_role NVARCHAR(100) NULL,
    citizenship NVARCHAR(50) NULL,
    passport_number NVARCHAR(100) NULL,
    kitas_kitap_number NVARCHAR(100) NULL,
    father_name NVARCHAR(255) NULL,
    mother_name NVARCHAR(255) NULL,
    created_at DATETIME NOT NULL DEFAULT GETDATE(),
    CONSTRAINT fk_family_members_card FOREIGN KEY (family_card_id) REFERENCES family_cards(id) ON DELETE CASCADE
);

CREATE INDEX idx_family_cards_kk_number ON family_cards(kk_number);
CREATE INDEX idx_family_cards_head ON family_cards(family_head_name);
CREATE INDEX idx_family_cards_created ON family_cards(creation_date);

