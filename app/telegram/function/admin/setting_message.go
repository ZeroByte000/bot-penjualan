// app/telegram/function/admin/setting_message.go

package admin

import (
    "bot-penjualan/app/models"
    "bot-penjualan/app/types"
    "fmt"
    "log"
    "strings"

    "gopkg.in/telebot.v3"
    tele "gopkg.in/telebot.v3"
)

type EditState struct {
    TemplateKey string
    Action      string
}

var editingState = make(map[int64]EditState)

// OnEditMessage adalah handler untuk memulai proses edit pesan
func OnEditMessage(c *types.AppContext) error {
    if c.User.Role != models.AdminRole {
        return c.Send("⛔ Anda tidak memiliki izin untuk menggunakan perintah ini.")
    }

    var templates []models.MessageTemplate
    err := c.DB.Select(&templates, "SELECT template_key FROM message_templates ORDER BY template_key")
    if err != nil {
        log.Printf("Gagal mengambil daftar template: %v", err)
        return c.Send("Terjadi kesalahan saat mengambil daftar pesan.")
    }

    if len(templates) == 0 {
        return c.Send("Tidak ada pesan yang bisa diedit.")
    }

    var messageList strings.Builder
    messageList.WriteString("Silakan pilih pesan yang ingin Anda edit:\n\n")

    var buttons []telebot.InlineButton
    for i, tmpl := range templates {
        formattedName := strings.Title(strings.ReplaceAll(tmpl.TemplateKey, "_", " "))
        messageList.WriteString(fmt.Sprintf("%d. %s\n", i+1, formattedName))

        buttons = append(buttons, telebot.InlineButton{
            Text: fmt.Sprintf("%d.", i+1),
            Data: "edit_msg_" + tmpl.TemplateKey,
        })
    }

    // Atur tombol ke dalam keyboard dengan 5 kolom
    var keyboard [][]telebot.InlineButton
    for i := 0; i < len(buttons); i += 5 {
        end := i + 5
        if end > len(buttons) {
            end = len(buttons)
        }
        keyboard = append(keyboard, buttons[i:end])
    }

    backButtonRow := []telebot.InlineButton{
        {Text: "🔙 Kembali ke Menu Utama", Data: "back_to_main_menu"},
    }
    keyboard = append(keyboard, backButtonRow)

    markup := &telebot.ReplyMarkup{
        InlineKeyboard: keyboard,
    }

    // PERBAIKAN: Edit pesan yang ada (menu pengaturan) menjadi daftar pesan
    msg := c.Callback().Message
    if msg == nil {
        log.Println("ERROR: Callback message is nil! Tidak bisa edit pesan.")
        return c.Send(messageList.String(), markup)
    }

    // Periksa apakah pesan asli memiliki foto
    if msg.Photo != nil {
        // Jika ya, edit caption pesan foto tersebut
        newPhoto := &telebot.Photo{
            File: telebot.File{
                FileID: msg.Photo.FileID, // Gunakan FileID dari foto yang sama
            },
            Caption: messageList.String(), // Ganti dengan teks baru
        }
        _, err = c.Bot().EditMedia(msg, newPhoto, &telebot.SendOptions{
            ParseMode:   telebot.ModeMarkdown,
            ReplyMarkup: markup,
        })
    } else {
        // Jika tidak ada foto, edit sebagai pesan teks
        _, err = c.Bot().Edit(
            msg,
            messageList.String(),
            &telebot.SendOptions{
                ParseMode:   telebot.ModeMarkdown,
                ReplyMarkup: markup,
            },
        )
    }

    if err != nil {
        log.Printf("Gagal mengedit pesan menjadi daftar pesan: %v", err)
        // Jika edit gagal, kirim sebagai pesan baru sebagai fallback
        return c.Send(messageList.String(), markup)
    }

    return nil
}

// HandleMessageSelection menangani ketika admin memilih pesan dari daftar
func HandleMessageSelection(c *types.AppContext) error {
    templateKey := strings.TrimPrefix(c.Callback().Data, "edit_msg_")

    var tmpl models.MessageTemplate
    err := c.DB.Get(&tmpl, "SELECT * FROM message_templates WHERE template_key = $1", templateKey)
    if err != nil {
        log.Printf("Gagal mengambil detail template '%s': %v", templateKey, err)
        return c.Respond(&telebot.CallbackResponse{Text: "❌ Gagal mengambil detail pesan."})
    }

    var responseContent strings.Builder
    formattedName := strings.Title(strings.ReplaceAll(tmpl.TemplateKey, "_", " "))
    responseContent.WriteString(fmt.Sprintf("✏️ Anda sedang mengedit pesan: *%s*\n\n", formattedName))
    responseContent.WriteString("💬 *Konten Saat Ini:*\n")
    responseContent.WriteString("```")
    responseContent.WriteString(tmpl.Content)
    responseContent.WriteString("```\n\n")
    responseContent.WriteString("Silakan pilih apa yang ingin Anda edit:")

    keyboard := [][]telebot.InlineButton{
        {
            {Text: "✏️ Edit Pesan Saja", Data: "edit_text_" + templateKey},
            {Text: "🖼️ Edit Foto Saja", Data: "edit_photo_" + templateKey},
        },
        {
            {Text: "✏️ Edit Pesan + Foto", Data: "edit_both_" + templateKey},
        },
        {
            {Text: "🔙 Kembali ke Daftar", Data: "back_to_edit_list"},
        },
    }

    markup := &telebot.ReplyMarkup{
        InlineKeyboard: keyboard,
    }

    // PERBAIKAN: Edit pesan yang ada (daftar pesan) untuk menampilkan pilihan aksi
    msg := c.Callback().Message
    if msg == nil {
        log.Println("ERROR: Callback message is nil di HandleMessageSelection! Tidak bisa edit pesan.")
        return c.Send(responseContent.String(), &telebot.SendOptions{ParseMode: telebot.ModeMarkdown, ReplyMarkup: markup})
    }

    // Periksa apakah pesan asli memiliki foto
    if msg.Photo != nil {
        // Jika ya, edit caption pesan foto tersebut
        newPhoto := &telebot.Photo{
            File: telebot.File{
                FileID: msg.Photo.FileID,
            },
            Caption: responseContent.String(),
        }
        _, err = c.Bot().EditMedia(msg, newPhoto, &telebot.SendOptions{
            ParseMode:   telebot.ModeMarkdown,
            ReplyMarkup: markup,
        })
    } else {
        // Jika tidak ada foto, edit sebagai pesan teks
        _, err = c.Bot().Edit(
            msg,
            responseContent.String(),
            &telebot.SendOptions{
                ParseMode:   telebot.ModeMarkdown,
                ReplyMarkup: markup,
            },
        )
    }

    if err != nil {
        log.Printf("Gagal menampilkan konten pesan yang dipilih: %v", err)
        // Jika edit gagal, kirim sebagai pesan baru sebagai fallback
        return c.Send(responseContent.String(), &telebot.SendOptions{ParseMode: telebot.ModeMarkdown, ReplyMarkup: markup})
    }

    return c.Respond(&telebot.CallbackResponse{})
}

func HandleEditActionSelection(c *types.AppContext) error {
    data := c.Callback().Data
    var action, templateKey string

    if strings.HasPrefix(data, "edit_both_") {
        action = "both"
        templateKey = strings.TrimPrefix(data, "edit_both_")
    } else if strings.HasPrefix(data, "edit_text_") {
        action = "text"
        templateKey = strings.TrimPrefix(data, "edit_text_")
    } else if strings.HasPrefix(data, "edit_photo_") {
        action = "photo"
        templateKey = strings.TrimPrefix(data, "edit_photo_")
    } else {
        return c.Respond(&telebot.CallbackResponse{Text: "Aksi tidak dikenali."})
    }

    editingState[c.Sender().ID] = EditState{
        TemplateKey: templateKey,
        Action:      action,
    }

    var promptText string
    switch action {
    case "text":
        promptText = "✏️ *Mode Edit Teks*\n\nSilakan kirim konten teks baru untuk pesan ini."
    case "photo":
        promptText = "🖼️ *Mode Edit Foto*\n\nSilakan kirim foto baru untuk pesan ini."
    case "both":
        promptText = "📝 *Mode Edit Lengkap*\n\nSilakan kirim konten baru (teks atau foto) untuk menggantikan seluruh pesan."
    }

    // PERBAIKAN: Edit pesan yang ada untuk menampilkan instruksi
    msg := c.Callback().Message
    if msg == nil {
        log.Println("ERROR: Callback message is nil di HandleEditActionSelection! Tidak bisa edit pesan.")
        return c.Send(promptText, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
    }

    // Periksa apakah pesan asli memiliki foto
    if msg.Photo != nil {
        // Jika ya, edit caption pesan foto tersebut
        newPhoto := &telebot.Photo{
            File: telebot.File{
                FileID: msg.Photo.FileID,
            },
            Caption: promptText,
        }
        _, err := c.Bot().EditMedia(msg, newPhoto, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
        if err != nil {
            log.Printf("Gagal mengedit pesan instruksi (foto): %v", err)
            return c.Send(promptText, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
        }
    } else {
        // Jika tidak ada foto, edit sebagai pesan teks
        _, err := c.Bot().Edit(msg, promptText, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
        if err != nil {
            log.Printf("Gagal mengedit pesan instruksi (teks): %v", err)
            return c.Send(promptText, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
        }
    }

    return c.Respond(&telebot.CallbackResponse{})
}

// getMessageText mengekstrak teks dari object message, termasuk caption foto.
func getMessageText(m *tele.Message) string {
    if m == nil {
        return ""
    }

    // Jika text ada → pakai
    if m.Text != "" {
        return m.Text
    }

    // Jika caption foto ada → pakai
    if m.Caption != "" {
        return m.Caption
    }

    // Jika data lain ada (misal dari button callback), abaikan
    return ""
}


// HandleNewContent menangani konten baru (teks atau foto) yang dikirim admin
func HandleNewContent(c *types.AppContext) error {
    state, isEditing := editingState[c.Sender().ID]
    if !isEditing {
        return nil
    }

    defer delete(editingState, c.Sender().ID)

    // PERBAIKAN: Log pesan yang diterima dari admin untuk debugging
    log.Printf("Pesan diterima dari admin. Aksi: %s, Text: '%s', PhotoID: '%s'", state.Action, getMessageText(c.Message()), func() string {
        if c.Message().Photo != nil {
            return c.Message().Photo.FileID
        }
        return "nil"
    }())

    // Ambil semua data lama untuk memastikan tidak ada yang hilang
    var oldTmpl models.MessageTemplate
    if err := c.DB.Get(&oldTmpl, "SELECT * FROM message_templates WHERE template_key = $1", state.TemplateKey); err != nil {
        log.Printf("Gagal mengambil data lama template '%s': %v", state.TemplateKey, err)
        return c.Send("❌ Terjadi kesalahan saat mengambil data lama.")
    }

    // Siapkan data untuk update, mulai dengan data lama
    updateData := oldTmpl

    switch state.Action {
    case "text":
        if getMessageText(c.Message()) == "" {
            return c.Send("⚠️ Anda memilih untuk mengedit teks. Silakan kirim pesan teks.")
        }
        updateData.Content = getMessageText(c.Message())
        // Jika sebelumnya foto, tetap sebagai foto dengan caption baru
        // Jika sebelumnya teks, tetap sebagai teks
        // ContentType tidak perlu diubah jika sudah benar
    case "photo":
        if c.Message().Photo == nil {
            return c.Send("⚠️ Anda memilih untuk mengedit foto. Silakan kirim sebuah foto.")
        }
        fileID := c.Message().Photo.FileID
        updateData.FileID = &fileID
        photoType := "photo"
        updateData.ContentType = &photoType
        // Content (caption) tetap sama seperti yang lama
    case "both":
        if c.Message().Photo != nil {
            fileID := c.Message().Photo.FileID
            photoType := "photo"
            updateData.ContentType = &photoType
            updateData.FileID = &fileID
            
            // SIMPAN CAPTION JIKA ADA
            if getMessageText(c.Message()) != "" {
                updateData.Content = getMessageText(c.Message())
            } else {
                updateData.Content = "" // Kalau admin kirim foto tanpa caption
            }

        } else {
            textType := "text"
            updateData.ContentType = &textType
            updateData.Content = getMessageText(c.Message())
            updateData.FileID = nil
        }

    }

    // PERBAIKAN: Log data yang akan di-update ke database
    log.Printf("Akan memperbarui template '%s' dengan data: %+v", state.TemplateKey, updateData)

    query := `UPDATE message_templates 
              SET content = :content, content_type = :content_type, file_id = :file_id, updated_at = NOW() 
              WHERE template_key = :template_key`

    result, err := c.DB.NamedExec(query, updateData)
    if err != nil {
        log.Printf("Gagal memperbarui template '%s': %v", state.TemplateKey, err)
        return c.Send("❌ Gagal memperbarui pesan. Terjadi kesalahan database.")
    }

    // PERBAIKAN: Log jumlah baris yang terpengaruh
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        log.Printf("Tidak bisa mendapatkan jumlah baris yang terpengaruh: %v", err)
    } else {
        log.Printf("Query update berhasil. %d baris terpengaruh untuk template '%s'.", rowsAffected, state.TemplateKey)
        if rowsAffected == 0 {
            log.Printf("PERINGATAN: Tidak ada baris yang diperbarui untuk template_key '%s'.", state.TemplateKey)
        }
    }

    return c.Send(fmt.Sprintf("✅ Pesan '%s' berhasil diperbarui!", state.TemplateKey))
}