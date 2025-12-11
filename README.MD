```
bot-penjualan/
├── .env
├── go.mod
├── go.sum
├── main.go
├── app/
│   ├── models/
│   │   └── models.go      // Struct untuk mapping database
│   ├── telegram/
│   │   ├── handler/
│   │   │   ├── admin.go   // Handler untuk perintah admin
│   │   │   ├── callback.go // Handler untuk tombol inline (callback)
│   │   │   └── user.go    // Handler untuk perintah user
│   │   └── function/
│   │       ├── broadcast.go
│   │       ├── menu.go
│   │       ├── product.go
│   │       ├── template.go
│   │       └── user.go
│   └── type/
│       └── context.go     // Custom context untuk melewatkan DB dan config
├── config/
│   └── config.go          // Load konfigurasi dari .env
└── database/
    └── db.go              // Koneksi ke database
```
