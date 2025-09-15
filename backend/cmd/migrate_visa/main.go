package main

import (
    "asta-karya-application/infrastructure/config"
    "database/sql"
    "log"
)

func ensureVisaApplications(db *sql.DB) {
    var exists int
    if err := db.QueryRow("SELECT COUNT(*) FROM sys.objects WHERE object_id = OBJECT_ID(@name) AND type = 'U'", sql.Named("name", "visa_applications")).Scan(&exists); err != nil {
        log.Fatalf("check table visa_applications failed: %v", err)
    }
    if exists > 0 {
        log.Println("table visa_applications already exists")
        return
    }
    create := `CREATE TABLE visa_applications (
        id INT PRIMARY KEY IDENTITY(1,1),
        photo_url NVARCHAR(500) NULL,
        first_name NVARCHAR(150) NOT NULL,
        last_name NVARCHAR(150) NOT NULL,
        birth_date DATE NOT NULL,
        birth_place NVARCHAR(150) NULL,
        gender NVARCHAR(10) NOT NULL,
        marital_status NVARCHAR(50) NULL,
        citizenship NVARCHAR(50) NOT NULL,
        nik NVARCHAR(50) NULL,
        passport_type NVARCHAR(50) NULL,
        passport_number NVARCHAR(100) NOT NULL,
        passport_issue_place NVARCHAR(150) NULL,
        passport_issue_office NVARCHAR(150) NULL,
        passport_issue_date DATE NULL,
        passport_expiry_date DATE NULL,
        purpose_to_japan NVARCHAR(300) NULL,
        stay_duration NVARCHAR(100) NULL,
        arrival_date DATE NULL,
        destination_airport NVARCHAR(150) NULL,
        airline_name NVARCHAR(150) NULL,
        stay_address_japan NVARCHAR(300) NULL,
        kumiai_name NVARCHAR(200) NULL,
        kumiai_phone NVARCHAR(50) NULL,
        kumiai_address NVARCHAR(300) NULL,
        ktp_address NVARCHAR(300) NULL,
        phone NVARCHAR(50) NULL,
        email NVARCHAR(150) NULL,
        lpk_name NVARCHAR(200) NULL,
        lpk_phone NVARCHAR(50) NULL,
        lpk_address NVARCHAR(300) NULL,
        created_at DATETIME NOT NULL DEFAULT GETDATE()
    );
    CREATE INDEX idx_visa_app_passport ON visa_applications(passport_number);
    CREATE INDEX idx_visa_app_name ON visa_applications(last_name, first_name);
    CREATE INDEX idx_visa_app_created ON visa_applications(created_at);`
    if _, err := db.Exec(create); err != nil {
        log.Fatalf("create visa_applications failed: %v", err)
    }
    log.Println("table visa_applications created")
}

func main() {
    db := config.NewDB()
    defer db.Close()
    ensureVisaApplications(db)
    log.Println("Visa migration completed")
}

