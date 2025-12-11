package function

import (
    "bot-penjualan/app/models"
    "log"

	"github.com/jmoiron/sqlx"
)

// GetBotSetting mengambil nilai pengaturan tunggal dari database berdasarkan kuncinya.
// Jika tidak ditemukan, akan mengembalikan string kosong dan error.
func GetBotSetting(db interface{}, settingKey string) (string, error) {
    // Diasumsikan 'db' adalah tipe *sqlx.DB atau serupa yang memiliki metode Get
    var setting models.BotSetting
    err := db.(*sqlx.DB).Get(&setting, "SELECT setting_value FROM bot_settings WHERE setting_key = $1", settingKey)
    if err != nil {
        // Log error jika tidak ditemukan, tapi biarkan caller yang memutuskan
        log.Printf("Pengaturan '%s' tidak ditemukan di database, mengembalikan nilai kosong.", settingKey)
        return "", err
    }
    return setting.SettingValue, nil
}