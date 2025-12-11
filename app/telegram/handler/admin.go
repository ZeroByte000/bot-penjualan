// app/telegram/handler/admin.go
package handler

import (
    "bot-penjualan/app/telegram/function"
    "bot-penjualan/app/telegram/function/admin"
    "bot-penjualan/app/types"
)

// OnAdminPanel menampilkan panel menu admin
func OnAdminPanel(c *types.AppContext) error {
    // PERBAIKI: Tambahkan `nil` sebagai argumen kedua
    return function.SendMainMenu(c, nil)
}

// OnEditMessage adalah handler untuk memulai proses edit pesan
func OnEditMessage(c *types.AppContext) error {
    return admin.OnEditMessage(c)
}