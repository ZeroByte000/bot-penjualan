// app/telegram/function/menu.go

package function

import (
    "bot-penjualan/app/types"
    "bytes"
    "log"
    "strings"
    "text/template"
    "time"

    "gopkg.in/telebot.v3"
)


// SendMainMenu mengirim atau mengedit pesan menu utama berdasarkan role user
func SendMainMenu(c *types.AppContext, data interface{}) error {
    // ... (kode ini sudah benar dan tidak perlu diubah) ...
    // 1. Tentukan template_key berdasarkan role user
    var templateKey string
    if IsAdmin(c.User.TelegramID, c.Cfg.AdminIDs) {
        templateKey = "welcome_admin_message"
    } else {
        templateKey = "welcome_message"
    }

    // Ambil template pesan yang sesuai dari database
    welcomeTemplate, err := GetTemplate(c.DB, templateKey)
    if err != nil {
        log.Printf("Template '%s' tidak ditemukan: %v", templateKey, err)
        return c.Send("Terjadi kesalahan, template pesan selamat datang tidak ditemukan.")
    }

    // 2. Jika data nil, buat TemplateData dari user context
    if data == nil {
        totalUsers, totalOrders, err := GetBotStats(c.DB)
        if err != nil {
            totalUsers = 0
            totalOrders = 0
        }
        start := time.Now()
        _ = c.DB.Ping()
        latency := time.Since(start).String()

        data = TemplateData{
            User:        c.User,
            TotalUsers:  totalUsers,
            TotalOrders: totalOrders,
            Latency:     latency,
        }
    }

    // 3. Parsing konten template
    t, err := template.New("message").Parse(welcomeTemplate.Content)
    if err != nil {
        log.Printf("Error parsing template '%s': %v", templateKey, err)
        return c.Send("Terjadi kesalahan saat memproses pesan.")
    }

    var buf bytes.Buffer
    if err := t.Execute(&buf, data); err != nil {
        log.Printf("Error executing template '%s': %v", templateKey, err)
        return c.Send("Terjadi kesalahan saat menyiapkan pesan.")
    }
    parsedText := buf.String()

    // 4. Buat inline keyboard
    var menu telebot.ReplyMarkup
    if IsAdmin(c.User.TelegramID, c.Cfg.AdminIDs) {
        menu = telebot.ReplyMarkup{
            InlineKeyboard: [][]telebot.InlineButton{
                {{Text: "👥 Kelola User", Data: "admin_manage_users"}, {Text: "📦 Kelola Produk", Data: "admin_manage_products"}},
                {{Text: "📢 Broadcast", Data: "admin_broadcast"}, {Text: "⚙️ Pengaturan", Data: "admin_settings"}},
                {{Text: "📊 Laporan", Data: "admin_reports"}},
            },
        }
    } else {
        menu = telebot.ReplyMarkup{
            InlineKeyboard: [][]telebot.InlineButton{
                {{Text: "🛒 Produk", Data: "user_buy_product"}, {Text: "💰 Isi Saldo", Data: "user_deposit"}},
                {{Text: "ℹ️ Bantuan", Data: "user_help"}},
            },
        }
    }

    // 5. Tentukan ParseMode
    parseMode := telebot.ModeDefault
    if welcomeTemplate.ParseMode != nil {
        parseModeStr := *welcomeTemplate.ParseMode
        if strings.ToUpper(parseModeStr) == "HTML" {
            parseMode = telebot.ModeHTML
        } else if strings.Contains(strings.ToUpper(parseModeStr), "MARKDOWN") {
            parseMode = telebot.ModeMarkdown
        }
    }

    // 6. Kirim atau Edit pesan
    isPhotoTemplate := welcomeTemplate.ContentType != nil && *welcomeTemplate.ContentType == "photo" && welcomeTemplate.FileID != nil

    if c.Callback() != nil {
        // Mode: Edit pesan yang ada
        msg := c.Callback().Message
        if isPhotoTemplate {
            photo := &telebot.Photo{
                File: telebot.File{
                    FileID: *welcomeTemplate.FileID,
                },
                Caption: parsedText,
            }
            _, err = c.Bot().EditMedia(
                msg,
                photo,
                &telebot.SendOptions{
                    ParseMode:   parseMode,
                    ReplyMarkup: &menu,
                },
            )
        } else {
            _, err = c.Bot().Edit(
                msg,
                parsedText,
                &telebot.SendOptions{
                    ParseMode:   parseMode,
                    ReplyMarkup: &menu,
                },
            )
        }
        if err != nil {
            log.Printf("Error editing message: %v", err)
        }
        return err
    } else {
        // Mode: Kirim pesan baru
        if isPhotoTemplate {
            photo := &telebot.Photo{
                File: telebot.File{
                    FileID: *welcomeTemplate.FileID,
                },
                Caption: parsedText,
            }
            return c.Send(
                photo,
                &telebot.SendOptions{
                    ParseMode:   parseMode,
                    ReplyMarkup: &menu,
                },
            )
        } else {
            return c.Send(
                parsedText,
                &telebot.SendOptions{
                    ParseMode:   parseMode,
                    ReplyMarkup: &menu,
                },
            )
        }
    }
}


// SendSettingsMenu menampilkan sub-menu pengaturan untuk admin dengan mengedit pesan sebelumnya
func SendSettingsMenu(c *types.AppContext) error {
    menu := &telebot.ReplyMarkup{
        InlineKeyboard: [][]telebot.InlineButton{
            {
                {Text: "✏️ Edit Pesan Bot", Data: "settings_edit_messages"},
                {Text: "📊 Edit Status Bot", Data: "settings_status"},
            },
            {
                {Text: "🔙 Kembali", Data: "back_to_main_menu"},
            },
        },
    }

    newText := "⚙️ *Menu Pengaturan*\n\nSilakan pilih yang ingin Anda kelola:"

    // Ambil pesan asal dari callback
    msg := c.Callback().Message
    if msg == nil {
        log.Println("ERROR: Callback message is nil! Tidak bisa edit pesan.")
        return c.Send(newText, &telebot.SendOptions{
            ParseMode:   telebot.ModeMarkdown,
            ReplyMarkup: menu,
        })
    }

    // PERBAIKAN: Periksa apakah pesan asli memiliki foto
    if msg.Photo != nil {
        // Jika ya, edit caption pesan foto tersebut
        newPhoto := &telebot.Photo{
            File: telebot.File{
                FileID: msg.Photo.FileID, // Gunakan FileID dari foto yang sama
            },
            Caption: newText, // Ganti dengan teks baru
        }
        _, err := c.Bot().EditMedia(msg, newPhoto, &telebot.SendOptions{
            ParseMode:   telebot.ModeMarkdown,
            ReplyMarkup: menu,
        })
        if err != nil {
            log.Printf("Gagal mengedit menu pengaturan (foto): %v", err)
            return err
        }
    } else {
        // Jika tidak ada foto, edit sebagai pesan teks
        _, err := c.Bot().Edit(
            msg,
            newText,
            &telebot.SendOptions{
                ParseMode:   telebot.ModeMarkdown,
                ReplyMarkup: menu,
            },
        )
        if err != nil {
            log.Printf("Gagal mengedit menu pengaturan (teks): %v", err)
            return err
        }
    }

    return nil
}