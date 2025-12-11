// app/telegram/handler/callback.go

package handler

import (
    "log"
    "strings"

    "bot-penjualan/app/telegram/function/admin"
    "bot-penjualan/app/telegram/function"
    "bot-penjualan/app/types"
    "gopkg.in/telebot.v3"
)

// OnCallbackQuery menangani semua callback query dari tombol inline
func OnCallbackQuery(c *types.AppContext) error {
    callback := c.Callback()
    data := callback.Data

    log.Println("Callback masuk:", data)

    if err := c.Respond(&telebot.CallbackResponse{Text: "Memproses..."}); err != nil {
        log.Printf("Gagal merespon callback: %v", err)
    }

    switch data {
    case "user_profile":
        return OnMyProfile(c)
    case "user_buy_product":
        return OnBuy(c)
    case "user_deposit":
        return OnDeposit(c)
    case "admin_manage_users":
        return c.Send("Panel kelola user akan segera hadir.")
    case "admin_manage_products":
        return c.Send("Panel kelola produk akan segera hadir.")
    case "admin_broadcast":
        return c.Send("Panel broadcast akan segera hadir.")
    case "admin_settings":
        return function.SendSettingsMenu(c)
    case "admin_reports":
        return c.Send("Panel laporan akan segera hadir.")
    case "back_to_main_menu":
        return function.SendMainMenu(c, nil)

    case "settings_status":
        log.Println("Callback: settings_status -> Memanggil admin.OnEditBotStatus")
        return admin.OnEditBotStatus(c)

    case "settings_set_qris":
        log.Println("Callback: settings_set_qris -> Memanggil admin.OnSetQris")
        return admin.OnSetQris(c)        

    case "settings_edit_messages":
        log.Println("Callback: settings_edit_messages -> Memanggil admin.OnEditMessage")
        return admin.OnEditMessage(c)
    case "back_to_edit_list": // TAMBAHKAN INI
        log.Println("Callback: back_to_edit_list -> Kembali ke daftar pesan")
        return admin.OnEditMessage(c)
    default:
        if strings.HasPrefix(data, "set_mode_") {
            log.Printf("Callback untuk toggle status bot terdeteksi: %s", data)
            return admin.HandleBotStatusToggle(c)
        }



        // Cek apakah callback adalah untuk memilih template pesan yang akan diedit
        if strings.HasPrefix(data, "edit_msg_") {
            log.Printf("Callback dengan pola terdeteksi: %s -> Memanggil admin.HandleMessageSelection", data)
            return admin.HandleMessageSelection(c)
        }

        // Cek apakah callback adalah untuk memilih aksi edit (teks, foto, both)
        if strings.HasPrefix(data, "edit_") {
            log.Printf("Callback aksi edit terdeteksi: %s -> Memanggil admin.HandleEditActionSelection", data)
            return admin.HandleEditActionSelection(c)
        }

        log.Printf("Peringatan: Callback data tidak dikenali: %s", data)
        return nil
    }
}