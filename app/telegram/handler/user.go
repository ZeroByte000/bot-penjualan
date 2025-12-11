// app/telegram/handler/user.go
package handler

import (
    "bot-penjualan/app/telegram/function"
    "bot-penjualan/app/types"
    "log"
    "time"
	"fmt"

    "gopkg.in/telebot.v3"
)

// OnStart adalah handler untuk perintah /start
func OnStart(c *types.AppContext) error {
    // 1. Siapkan data untuk template
    totalUsers, totalOrders, err := function.GetBotStats(c.DB)
    if err != nil {
        log.Printf("Gagal mengambil statistik bot: %v", err)
    }

    start := time.Now()
    if err := c.DB.Ping(); err != nil {
        log.Printf("Gagal ping DB untuk mengukur latensi: %v", err)
    }
    latency := time.Since(start).String()

    data := function.TemplateData{
        User:        c.User,
        TotalUsers:  totalUsers,
        TotalOrders: totalOrders,
        Latency:     latency,
    }

    // 2. Kirim pesan selamat datang beserta menu inline-nya dalam satu pesan
    if err := function.SendMainMenu(c, data); err != nil {
        log.Printf("Gagal mengirim pesan selamat datang dengan menu: %v", err)
    }

    // 3. PEMANGGILAN KE SendMainMenuKeyboard SUDAH DIHAPUS

    return nil
}

// OnMyProfile menampilkan informasi profil user
func OnMyProfile(c *types.AppContext) error { 
    user := c.User
    profileText := fmt.Sprintf(
        "<b>👤 Profil Anda</b>\n\n"+
            "🆔 ID: <code>%d</code>\n"+
            "👨‍💼 Nama: %s %s\n"+
            "🔖 Role: <code>%s</code>\n"+
            "💳 Saldo: <b>Rp %.2f</b>",
        user.TelegramID,
        user.FirstName, user.LastName,
        user.Role,
        user.Balance,
    )

    return c.Send(profileText, &telebot.SendOptions{ParseMode: telebot.ModeHTML})
}

// OnBalance menampilkan saldo user
func OnBalance(c *types.AppContext) error {
    user := c.User
    balanceText := fmt.Sprintf("💳 Saldo Anda saat ini: <b>Rp %.2f</b>", user.Balance)
    return c.Send(balanceText, &telebot.SendOptions{ParseMode: telebot.ModeHTML})
}

// OnBuy adalah handler untuk perintah /buy
func OnBuy(c *types.AppContext) error {
    // TODO: Implementasi logika pembelian
    // 1. Tampilkan daftar kategori produk
    // 2. User pilih kategori
    // 3. Tampilkan produk dalam kategori tersebut
    // 4. User pilih produk
    // 5. Konfirmasi pembelian
    // 6. Proses pembayaran (kurangi saldo, dll.)
    // 7. Kirim produk jika berhasil
    return c.Send("Fitur pembelian sedang dalam pengembangan.")
}

// OnDeposit adalah handler untuk perintah /deposit
func OnDeposit(c *types.AppContext) error {
    // TODO: Implementasi logika deposit
    // 1. Tampilkan metode pembayaran (QRIS, dll.)
    // 2. User pilih metode dan jumlah
    // 3. Buat catatan deposit di DB dengan status 'pending'
    // 4. Berikan instruksi pembayaran (QR Code, nomor VA, dll.)
    // 5. (Butuh webhook dari payment gateway) Update status deposit menjadi 'success' dan tambahkan saldo user.
    return c.Send("Fitur deposit sedang dalam pengembangan.")
}

func OnHistory(c *types.AppContext) error {
    return c.Send("Fitur lihat histori transaksi akan segera hadir.")
}

func OnChatAdmin(c *types.AppContext) error {
    // TODO: Implementasi fitur chat admin
    // Bisa dengan meneruskan pesan user ke admin atau memberikan kontak admin
    return c.Send("Silakan hubungi admin di @username_admin.")
}

func OnInformation(c *types.AppContext) error {
    // Gunakan template pesan informasi dari database
    return function.ParseAndSendTemplate(c, "information_message", nil)
}