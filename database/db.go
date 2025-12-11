// database/db.go
package database

import (
    "fmt"
    "log"

    "bot-penjualan/config"

    _ "github.com/lib/pq"
    "github.com/jmoiron/sqlx"
)

// InitDB membuat koneksi ke database PostgreSQL
func InitDB(cfg *config.Config) (*sqlx.DB, error) {
    // Buat string koneksi (DSN)
    dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName)

    // Buka koneksi ke database
    db, err := sqlx.Connect("postgres", dsn)
    if err != nil {
        return nil, fmt.Errorf("gagal terhubung ke database: %w", err)
    }

    // Verifikasi koneksi dengan ping
    if err := db.Ping(); err != nil {
        return nil, fmt.Errorf("gagal melakukan ping ke database: %w", err)
    }

    log.Println("Koneksi ke database berhasil.")
    return db, nil
}