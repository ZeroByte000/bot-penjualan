package main

import (
    "log"
    "time"

    "bot-penjualan/app/models"
    "bot-penjualan/app/telegram/handler"
    "bot-penjualan/app/telegram/function"
    "bot-penjualan/app/telegram/function/admin"
    "bot-penjualan/app/types"
    "bot-penjualan/config"
    "bot-penjualan/database"

    "gopkg.in/telebot.v3"
)

var startTime time.Time

func main() {
    startTime = time.Now()
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatalf("Gagal memuat konfigurasi: %v", err)
    }

    db, err := database.InitDB(cfg)
    if err != nil {
        log.Fatalf("Gagal menginisialisasi database: %v", err)
    }
    defer db.Close()

    bot, err := telebot.NewBot(telebot.Settings{
        Token:  cfg.BotToken,
        Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
    })
    if err != nil {
        log.Fatalf("Gagal membuat bot: %v", err)
    }

    bot.Use(func(next telebot.HandlerFunc) telebot.HandlerFunc {
        return func(c telebot.Context) error {
            sender := c.Sender()
            if sender == nil {
                return c.Send("Tidak dapat mengidentifikasi Anda.")
            }

            // 1. Cek mode akses bot
            accessMode, err := function.GetBotSetting(db, "access_mode")
            if err != nil {
                // Jika pengaturan tidak ada, anggap sebagai "public"
                log.Printf("Tidak bisa mendapatkan pengaturan 'access_mode', default ke 'public'. Error: %v", err)
                accessMode = "public"
            }

            var user *models.User

            // 2. Jika mode privat, cek keberadaan user
            if accessMode == "private" {
                user = &models.User{} // Inisialisasi pointer
                err = db.Get(user, "SELECT * FROM users WHERE telegram_id = $1", sender.ID)
                if err != nil {
                    // User tidak ditemukan di mode privat, tolak akses
                    log.Printf("Akses ditolak untuk user %d. User tidak terdaftar di mode privat.", sender.ID)

                    // Ambil template pesan penolak
                    denyTemplate, err := function.GetTemplate(db, "access_denied_private")
                    if err != nil {
                        log.Printf("Gagal mengambil template 'access_denied_private': %v", err)
                        // Kirim pesan default jika template tidak ada
                        return c.Send("⛔ Akses Ditolak. Bot ini dalam mode privat.")
                    }

                    // Tentukan ParseMode
                    parseMode := telebot.ModeDefault
                    if denyTemplate.ParseMode != nil {
                        if *denyTemplate.ParseMode == "HTML" {
                            parseMode = telebot.ModeHTML
                        } else if *denyTemplate.ParseMode == "Markdown" || *denyTemplate.ParseMode == "MarkdownV2" {
                            parseMode = telebot.ModeMarkdown
                        }
                    }

                    // Kirim pesan penolak dan hentikan proses
                    return c.Send(denyTemplate.Content, &telebot.SendOptions{ParseMode: parseMode})
                }
            } else {
                // 3. Jika mode publik, gunakan logika lama (GetOrCreateUser)
                user, err = function.GetOrCreateUser(db, sender.ID, sender.Username, sender.FirstName, sender.LastName, cfg.AdminIDs)
                if err != nil {
                    log.Printf("Error pada middleware GetOrCreateUser untuk ID %d: %v", sender.ID, err)
                    return c.Send("Terjadi kesalahan server. Silakan coba lagi nanti.")
                }
            }

            appCtx := &types.AppContext{
                Context: c,
                DB:      db,
                Cfg:     cfg,
                User:    user,
            }

            return next(appCtx)
        }
    })

	bot.Handle(telebot.OnCallback, func(c telebot.Context) error {
		return handler.OnCallbackQuery(c.(*types.AppContext))
	})

    bot.Handle("/start", func(c telebot.Context) error {
        return handler.OnStart(c.(*types.AppContext))
    })

    bot.Handle(telebot.OnMedia, func(c telebot.Context) error {
        appCtx := c.(*types.AppContext)
        if appCtx.User.Role == models.AdminRole {
            return admin.HandleNewContent(appCtx)
        }
        return nil
    })

    bot.Handle(telebot.OnPhoto, func(c telebot.Context) error {
        appCtx := c.(*types.AppContext)
        if appCtx.User.Role == models.AdminRole {
            return admin.HandleNewContent(appCtx)
        }
        return nil
    })

    bot.Handle(telebot.OnText, func(c telebot.Context) error {
        appCtx := c.(*types.AppContext)
        if appCtx.User.Role == models.AdminRole {
            return admin.HandleNewContent(appCtx)
        }
        return nil
    })

    bot.Handle(telebot.OnText, func(c telebot.Context) error {
        appCtx := c.(*types.AppContext)
        if appCtx.User.Role == models.AdminRole {
            // Prioritaskan pengecekan untuk edit pesan
            if _, isEditing := admin.EditingState[appCtx.Sender().ID]; isEditing {
                return admin.HandleNewContent(appCtx)
            }
            // TAMBAHKAN PENGECEKAN UNTUK SETING QRIS
            if _, isSettingQris := admin.QrisSettingState[appCtx.Sender().ID]; isSettingQris {
                return admin.HandleQrisCredentials(appCtx)
            }
        }
        return nil
    })    

    log.Println("Bot sedang berjalan...")
    bot.Start()
}