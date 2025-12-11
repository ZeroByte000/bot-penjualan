// app/telegram/function/admin/setting_bot.go

package admin

import (
    "bot-penjualan/app/models"
    "bot-penjualan/app/telegram/function"
    "bot-penjualan/app/types"
    "fmt"
    "log"
    "strings"

    "gopkg.in/telebot.v3"
)

var QrisSettingState = make(map[int64]bool)
var EditingState = make(map[int64]EditState)

// OnEditBotStatus menampilkan status bot saat ini dan tombol untuk mengubahnya
func OnEditBotStatus(c *types.AppContext) error {
    // Pastikan hanya admin yang bisa mengakses
    if c.User.Role != models.AdminRole {
        return c.Send("⛔ Anda tidak memiliki izin untuk menggunakan perintah ini.")
    }

    // Ambil status akses bot saat ini dari database
    currentMode, err := function.GetBotSetting(c.DB, "access_mode")
    if err != nil {
        // Jika pengaturan tidak ada, anggap sebagai "public"
        log.Printf("Gagal mengambil 'access_mode', asumsikan 'public': %v", err)
        currentMode = "public"
    }

    // Tentukan teks dan tombol berdasarkan status saat ini
    var statusText string
    var toggleButton telebot.InlineButton

    if currentMode == "private" {
        statusText = "🔒 *Status Bot: Privat*\n\nSaat ini, hanya pengguna yang terdaftar yang dapat menggunakan bot."
        toggleButton = telebot.InlineButton{Text: "🌐 Ubah ke Mode Publik", Data: "set_mode_public"}
    } else {
        statusText = "🌐 *Status Bot: Publik*\n\nSaat ini, siapa saja dapat menggunakan bot dan akan didaftarkan secara otomatis."
        toggleButton = telebot.InlineButton{Text: "🔒 Ubah ke Mode Privat", Data: "set_mode_private"}
    }

    // Buat keyboard dengan tombol toggle, tombol seting qris, dan kembali
    menu := &telebot.ReplyMarkup{
        InlineKeyboard: [][]telebot.InlineButton{
            {
                toggleButton,
                // TAMBAHKAN TOMBOL INI
                {Text: "🔑 Seting Qris", Data: "settings_set_qris"},
            },
            {
                {Text: "🔙 Kembali ke Pengaturan", Data: "admin_settings"},
            },
        },
    }

    // PERBAIKAN: Ambil pesan asal dari callback dan periksa tipenya
    msg := c.Callback().Message
    if msg == nil {
        // Fallback jika pesan callback tidak bisa diakses
        return c.Send(statusText, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown, ReplyMarkup: menu})
    }

    // Periksa apakah pesan asli memiliki foto
    if msg.Photo != nil {
        // Jika ya, edit caption pesan foto tersebut
        newPhoto := &telebot.Photo{
            File: telebot.File{
                FileID: msg.Photo.FileID, // Gunakan FileID dari foto yang sama
            },
            Caption: statusText, // Ganti dengan teks baru
        }
        _, err = c.Bot().EditMedia(msg, newPhoto, &telebot.SendOptions{
            ParseMode:   telebot.ModeMarkdown,
            ReplyMarkup: menu,
        })
    } else {
        // Jika tidak ada foto, edit sebagai pesan teks
        _, err = c.Bot().Edit(
            msg,
            statusText,
            &telebot.SendOptions{
                ParseMode:   telebot.ModeMarkdown,
                ReplyMarkup: menu,
            },
        )
    }

    if err != nil {
        log.Printf("Gagal menampilkan status bot: %v", err)
        // Jika edit gagal, kirim sebagai pesan baru sebagai fallback
        return c.Send(statusText, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown, ReplyMarkup: menu})
    }

    return c.Respond(&telebot.CallbackResponse{})
}


// HandleBotStatusToggle menangani perubahan status bot
func HandleBotStatusToggle(c *types.AppContext) error {
    // Pastikan hanya admin yang bisa mengakses
    if c.User.Role != models.AdminRole {
        return c.Send("⛔ Anda tidak memiliki izin untuk menggunakan perintah ini.")
    }

    // Tentukan mode baru dari data callback
    var newMode string
    if strings.HasSuffix(c.Callback().Data, "private") {
        newMode = "private"
    } else if strings.HasSuffix(c.Callback().Data, "public") {
        newMode = "public"
    } else {
        return c.Respond(&telebot.CallbackResponse{Text: "Perintah tidak dikenali."})
    }

    // Gunakan UPSERT untuk memperbarui atau menyisipkan pengaturan
    // Ini lebih aman karena akan berfungsi baik jika pengaturan sudah ada atau belum
    query := `
        INSERT INTO bot_settings (setting_key, setting_value, updated_at) 
        VALUES ('access_mode', $1, NOW())
        ON CONFLICT (setting_key) 
        DO UPDATE SET 
            setting_value = EXCLUDED.setting_value, 
            updated_at = NOW();
    `
    _, err := c.DB.Exec(query, newMode)
    if err != nil {
        log.Printf("Gagal memperbarui status bot: %v", err)
        return c.Respond(&telebot.CallbackResponse{Text: "❌ Gagal memperbarui status."})
    }

    log.Printf("Status bot berhasil diubah ke '%s' oleh admin %d", newMode, c.Sender().ID)

    // Kirim notifikasi sukses ke admin (alert popup)
    confirmText := fmt.Sprintf("✅ Status bot berhasil diubah ke *%s*!", strings.Title(newMode))
    err = c.Respond(&telebot.CallbackResponse{Text: confirmText, ShowAlert: true})
    if err != nil {
        log.Printf("Gagal mengirim response: %v", err)
    }

    // --- PERUBAHAN UTAMA ---
    // Jangan kirim pesan baru. Sebagai gantinya, edit pesan yang sama
    // untuk menampilkan status yang sudah diperbarui.
    // Panggil kembali OnEditBotStatus untuk me-refresh tampilan.
    return OnEditBotStatus(c)
}

func OnSetQris(c *types.AppContext) error {
    if c.User.Role != models.AdminRole {
        return c.Send("⛔ Anda tidak memiliki izin untuk menggunakan perintah ini.")
    }

    // Ambil kredensial lama jika ada
    oldCredentials, _ := function.GetBotSetting(c.DB, "qris_gateway_api_key")

    var statusText string
    if oldCredentials != "" {
        // Tampilkan kredensial lama yang ditutupi sebagian untuk keamanan
        parts := strings.Split(oldCredentials, ":")
        if len(parts) == 2 {
            username := parts[0]
            password := parts[1]
            maskedUsername := ""
            maskedPassword := ""
            if len(username) > 3 {
                maskedUsername = username[:2] + "****"
            } else {
                maskedUsername = "****"
            }
            if len(password) > 3 {
                maskedPassword = password[:2] + "****"
            } else {
                maskedPassword = "****"
            }
            statusText = fmt.Sprintf("🔑 *Pengaturan QRIS Gateway*\n\nKredensial saat ini:\n`%s`:`%s`\n\nSilakan kirim kredensial baru dengan format:\n`username:password`", maskedUsername, maskedPassword)
        } else {
            statusText = "🔑 *Pengaturan QRIS Gateway*\n\nKredensial saat ini tidak valid.\n\nSilakan kirim kredensial baru dengan format:\n`username:password`"
        }
    } else {
        statusText = "🔑 *Pengaturan QRIS Gateway*\n\nBelum ada kredensial yang diset.\n\nSilakan kirim kredensial dengan format:\n`username:password`\n\nContoh: `myuser:mypassword123`"
    }

    // Simpan state admin yang sedang mengatur
    QrisSettingState[c.Sender().ID] = true

    // Edit pesan yang ada untuk menampilkan instruksi
    msg := c.Callback().Message
    if msg == nil {
        return c.Send(statusText, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
    }

    _, err := c.Bot().Edit(msg, statusText, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
    if err != nil {
        log.Printf("Gagal menampilkan menu seting QRIS: %v", err)
        return c.Send(statusText, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
    }

    return c.Respond(&telebot.CallbackResponse{})
}

// HandleQrisCredentials menangani input kredensial dari admin
func HandleQrisCredentials(c *types.AppContext) error {
    // Cek apakah admin sedang dalam mode seting QRIS
    if !QrisSettingState[c.Sender().ID] {
        return nil // Abaikan jika tidak ada state
    }

    // Hapus state setelah proses selesai
    defer delete(QrisSettingState, c.Sender().ID)

    credentials := c.Message().Text
    if !strings.Contains(credentials, ":") || len(strings.Split(credentials, ":")) != 2 {
        return c.Send("⚠️ Format salah. Silakan kirim kredensial dengan format `username:password`.")
    }

    // Simpan ke database menggunakan UPSERT
    query := `
        INSERT INTO bot_settings (setting_key, setting_value, updated_at) 
        VALUES ('qris_gateway_api_key', $1, NOW())
        ON CONFLICT (setting_key) 
        DO UPDATE SET 
            setting_value = EXCLUDED.setting_value, 
            updated_at = NOW();
    `
    _, err := c.DB.Exec(query, credentials)
    if err != nil {
        log.Printf("Gagal menyimpan kredensial QRIS: %v", err)
        return c.Send("❌ Gagal menyimpan kredensial. Terjadi kesalahan database.")
    }

    log.Printf("Kredensial QRIS berhasil diperbarui oleh admin %d", c.Sender().ID)
    return c.Send("✅ Kredensial QRIS Gateway berhasil disimpan!")
}