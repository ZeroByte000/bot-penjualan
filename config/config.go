// config/config.go
package config

import (
    "log"
    "os"
    "strconv"
    "strings"

    "github.com/joho/godotenv"
)

// Config menyimpan semua konfigurasi yang dibutuhkan aplikasi
type Config struct {
    BotToken   string
    AdminIDs   []int64
    DBHost     string
    DBPort     string
    DBName     string
    DBUser     string
    DBPass     string
    AccessMode string
}

// LoadConfig membaca konfigurasi dari file .env
func LoadConfig() (*Config, error) {
    // Muat variabel dari file .env
    if err := godotenv.Load(); err != nil {
        log.Println("Peringatan: File .env tidak ditemukan. Menggunakan variabel lingkungan sistem.")
    }

    // Baca ID Admin dan konversi ke slice int64
    adminIDsStr := strings.Split(os.Getenv("ADMIN_IDS"), ",")
    adminIDs := make([]int64, 0, len(adminIDsStr))
    for _, idStr := range adminIDsStr {
        id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64)
        if err != nil {
            log.Printf("Gagal mem-parsing ID Admin: %s. Error: %v", idStr, err)
            continue
        }
        adminIDs = append(adminIDs, id)
    }

    return &Config{
        BotToken:   os.Getenv("BOT_TOKEN"),
        AdminIDs:   adminIDs,
        DBHost:     os.Getenv("DB_HOST"),
        DBPort:     os.Getenv("DB_PORT"),
        DBName:     os.Getenv("DB_NAME"),
        DBUser:     os.Getenv("DB_USER"),
        DBPass:     os.Getenv("DB_PASS"),
        AccessMode: os.Getenv("ACCESS_MODE"),
    }, nil
}