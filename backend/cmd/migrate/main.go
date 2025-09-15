package main

import (
	"asta-karya-application/infrastructure/config"
	"log"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlserver"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	db := config.NewDB()
	defer db.Close()

	driver, err := sqlserver.WithInstance(db, &sqlserver.Config{})
	if err != nil {
		log.Fatalf("Migration driver error: %v", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://infrastructure/migrations",
		"sqlserver", driver)
	if err != nil {
		log.Fatalf("Migration setup error: %v", err)
	}

	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			log.Println("Tidak ada perubahan migrasi.")
		} else {
			log.Fatalf("Migration error: %v", err)
		}
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Migration up error: %v", err)
	}

	log.Println("Migration finished successfully.")
}
