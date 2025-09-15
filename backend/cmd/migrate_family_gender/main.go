package main

import (
    "asta-karya-application/infrastructure/config"
    "database/sql"
    "log"
)

func colExists(db *sql.DB, table, col string) bool {
    var exists int
    if err := db.QueryRow("SELECT COUNT(*) FROM sys.columns WHERE Name = @col AND Object_ID = Object_ID(@tbl)", sql.Named("col", col), sql.Named("tbl", table)).Scan(&exists); err != nil {
        log.Fatalf("check column %s.%s failed: %v", table, col, err)
    }
    return exists > 0
}

func main() {
    db := config.NewDB()
    defer db.Close()

    // Ensure gender column exists
    if !colExists(db, "family_members", "gender") {
        if _, err := db.Exec("ALTER TABLE family_members ADD gender NVARCHAR(10) NULL"); err != nil {
            log.Fatalf("add gender column failed: %v", err)
        }
        log.Println("gender column added")
    } else {
        log.Println("gender column already exists")
    }

    // Migrate values from gender_kanji -> gender if source exists
    if colExists(db, "family_members", "gender_kanji") {
        // Map 男 -> Male, 女 -> Female; leave others NULL if not matched
        if _, err := db.Exec(`
            UPDATE family_members
            SET gender = CASE gender_kanji WHEN N'男' THEN 'Male' WHEN N'女' THEN 'Female' ELSE gender END
            WHERE gender IS NULL OR gender = ''
        `); err != nil {
            log.Fatalf("data migration failed: %v", err)
        }
        // Drop old column
        if _, err := db.Exec("ALTER TABLE family_members DROP COLUMN gender_kanji"); err != nil {
            log.Fatalf("drop gender_kanji failed: %v", err)
        }
        log.Println("migrated data and dropped gender_kanji column")
    } else {
        log.Println("gender_kanji column not found; nothing to migrate")
    }

    log.Println("Migration finished successfully.")
}

