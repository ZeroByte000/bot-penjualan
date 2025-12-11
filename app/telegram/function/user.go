// app/telegram/function/user.go
package function

import (
    "bot-penjualan/app/models"
    "database/sql"
    "fmt"
    "time" // Hapus "log" dari sini

    "github.com/jmoiron/sqlx"
)

// TemplateData adalah struktur data yang akan dikirim ke template
type TemplateData struct {
    User        *models.User
    TotalUsers  int
    TotalOrders int
    Latency     string
}

func GetBotStats(db *sqlx.DB) (totalUsers int, totalOrders int, err error) {
    // Ambil total user
    err = db.Get(&totalUsers, "SELECT COUNT(*) FROM users")
    if err != nil {
        return 0, 0, fmt.Errorf("gagal mengambil total user: %w", err)
    }

    // Ambil total transaksi
    err = db.Get(&totalOrders, "SELECT COUNT(*) FROM transactions")
    if err != nil {
        return 0, 0, fmt.Errorf("gagal mengambil total transaksi: %w", err)
    }

    return totalUsers, totalOrders, nil
}

// GetOrCreateUser mencari user berdasarkan Telegram ID. Jika tidak ada, buat user baru.
func GetOrCreateUser(db *sqlx.DB, telegramID int64, username, firstName, lastName string, adminIDs []int64) (*models.User, error) { // <-- Tambahkan parameter adminIDs
    var user models.User

    // Coba cari user yang sudah ada
    err := db.Get(&user, "SELECT * FROM users WHERE telegram_id = $1", telegramID)
    if err == nil {
        // User ditemukan, perbarui informasi terakhir kali dilihat
        _, updateErr := db.Exec("UPDATE users SET username = $1, first_name = $2, last_name = $3, updated_at = $4 WHERE telegram_id = $5",
            username, firstName, lastName, time.Now(), telegramID)
        if updateErr != nil {
            return nil, fmt.Errorf("gagal memperbarui data user: %w", updateErr)
        }
        return &user, nil
    }

    if err != sql.ErrNoRows {
        // Terjadi error lain selain "tidak ditemukan"
        return nil, fmt.Errorf("gagal mengambil data user: %w", err)
    }

    // User tidak ditemukan, buat user baru
    // Tentukan role berdasarkan apakah ID ada di daftar admin
    role := models.MemberRole
    if IsAdmin(telegramID, adminIDs) {
        role = models.AdminRole
    }

    newUser := models.User{
        TelegramID: telegramID,
        Username:   &username,
        FirstName:  &firstName,
        LastName:   &lastName,
        Role:       role, // Gunakan role yang sudah ditentukan
        Balance:    0,
        IsActive:   true,
        CreatedAt:  time.Now(),
        UpdatedAt:  time.Now(),
    }

    insertQuery := `INSERT INTO users (telegram_id, username, first_name, last_name, role, balance, is_active, created_at, updated_at)
                    VALUES (:telegram_id, :username, :first_name, :last_name, :role, :balance, :is_active, :created_at, :updated_at)
                    RETURNING id`

    rows, err := db.NamedQuery(insertQuery, newUser)
    if err != nil {
        return nil, fmt.Errorf("gagal membuat user baru: %w", err)
    }
    defer rows.Close()

    if rows.Next() {
        rows.Scan(&newUser.ID)
    }

    return &newUser, nil
}


// IsAdmin memeriksa apakah user adalah admin
func IsAdmin(telegramID int64, adminIDs []int64) bool {
    for _, id := range adminIDs {
        if id == telegramID {
            return true
        }
    }
    return false
}