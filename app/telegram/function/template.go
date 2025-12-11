// app/telegram/function/template.go
package function

import (
    "bot-penjualan/app/models"
    "bot-penjualan/app/types"
    "database/sql"
	"text/template"
    "fmt"
	"bytes"
	"log"

    "github.com/jmoiron/sqlx"
	"gopkg.in/telebot.v3"
)

// GetTemplate mengambil template pesan dari database berdasarkan kunci
func GetTemplate(db *sqlx.DB, key string) (*models.MessageTemplate, error) {
    var template models.MessageTemplate
    err := db.Get(&template, "SELECT * FROM message_templates WHERE template_key = $1", key)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("template dengan kunci '%s' tidak ditemukan", key)
        }
        return nil, fmt.Errorf("gagal mengambil template: %w", err)
    }
    return &template, nil
}

func ParseAndSendTemplate(c *types.AppContext, templateKey string, data interface{}) error {
    // 1. Ambil template dari database
    tmpl, err := GetTemplate(c.DB, templateKey)
    if err != nil {
        log.Printf("Error: Template dengan kunci '%s' tidak ditemukan. %v", templateKey, err)
        // Kirim pesan fallback jika template tidak ditemukan
        return c.Send("Terjadi kesalahan, template pesan tidak ditemukan.")
    }

    // 2. Parsing konten template
    t, err := template.New("message").Parse(tmpl.Content)
    if err != nil {
        log.Printf("Error parsing template '%s': %v", templateKey, err)
        return c.Send("Terjadi kesalahan saat memproses pesan.")
    }

    // 3. Eksekusi template dengan data yang diberikan
    var buf bytes.Buffer
    if err := t.Execute(&buf, data); err != nil {
        log.Printf("Error mengeksekusi template '%s': %v", templateKey, err)
        return c.Send("Terjadi kesalahan saat menyiapkan pesan.")
    }

    // 4. Tentukan ParseMode (HTML atau Markdown)
    parseMode := telebot.ModeDefault
    if tmpl.ParseMode != nil && *tmpl.ParseMode == "HTML" {
        parseMode = telebot.ModeHTML
    }

    // 5. Kirim pesan hasil parsing
    return c.Send(buf.String(), &telebot.SendOptions{ParseMode: parseMode})
}