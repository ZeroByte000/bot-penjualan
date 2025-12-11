// app/type/context.go
package types

import (
    "bot-penjualan/config"
    "bot-penjualan/app/models"

    "github.com/jmoiron/sqlx"
    "gopkg.in/telebot.v3"
)

// AppContext adalah custom context yang membawa data tambahan
type AppContext struct {
    telebot.Context
    DB  *sqlx.DB
    Cfg *config.Config
    User *models.User // Data user yang sedang berinteraksi
}