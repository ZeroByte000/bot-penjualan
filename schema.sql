-- =================================================================
-- Skema Database untuk Bot Telegram Penjualan Produk Digital
-- Sistem Database: PostgreSQL
-- =================================================================

-- Drop all tables in the correct order to start fresh (optional, for development)
-- DROP TABLE IF EXISTS broadcast_schedules;
-- DROP TABLE IF EXISTS deposits;
-- DROP TABLE IF EXISTS transactions;
-- DROP TABLE IF EXISTS product_details;
-- DROP TABLE IF EXISTS products;
-- DROP TABLE IF EXISTS message_templates;
-- DROP TABLE IF EXISTS users;
-- DROP TABLE IF EXISTS categories;
-- DROP TABLE IF EXISTS bot_settings;

-- Drop custom types
-- DROP TYPE IF EXISTS broadcast_target;
-- DROP TYPE IF EXISTS broadcast_status;
-- DROP TYPE IF EXISTS deposit_status;
-- DROP TYPE IF EXISTS transaction_status;
-- DROP TYPE IF EXISTS payment_method;
-- DROP TYPE IF EXISTS stock_type;
-- DROP TYPE IF EXISTS user_role;


-- =================================================================
-- 1. TIPE DATA KUSTOM (ENUMS)
-- Mendefinisikan tipe data yang memiliki nilai terbatas untuk menjaga konsistensi data.
-- =================================================================

CREATE TYPE user_role AS ENUM ('member', 'reseller', 'admin');
CREATE TYPE stock_type AS ENUM ('multi', 'single');
CREATE TYPE payment_method AS ENUM ('balance', 'qris_gateway');
CREATE TYPE transaction_status AS ENUM ('pending', 'success', 'failed', 'expired');
CREATE TYPE deposit_status AS ENUM ('pending', 'success', 'failed');
CREATE TYPE broadcast_status AS ENUM ('pending', 'sent', 'failed');
CREATE TYPE broadcast_target AS ENUM ('all', 'member', 'reseller');


-- =================================================================
-- 2. TABEL INTI (TANPA DEPENDENSI ATAU DEPENDENSI MINIMAL)
-- =================================================================

-- Tabel untuk menyimpan data pengguna bot.
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    telegram_id BIGINT UNIQUE NOT NULL,
    username VARCHAR(255),
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    role user_role NOT NULL DEFAULT 'member',
    balance DECIMAL(15, 2) NOT NULL DEFAULT 0.00,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tabel untuk mengelompokkan produk.
CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tabel untuk menyimpan pengaturan bot secara dinamis.
CREATE TABLE bot_settings (
    id SERIAL PRIMARY KEY,
    setting_key VARCHAR(100) UNIQUE NOT NULL,
    setting_value TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tabel untuk menyimpan template pesan yang bisa diedit admin.
CREATE TABLE message_templates (
    id SERIAL PRIMARY KEY,
    template_key VARCHAR(100) UNIQUE NOT NULL,
    content TEXT NOT NULL,
    parse_mode VARCHAR(10) DEFAULT 'HTML',
    content_type VARCHAR(20) DEFAULT 'text', -- Kolom baru
    file_id VARCHAR(255), -- Kolom baru
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- =================================================================
-- 3. TABEL PRODUK & DETAIL
-- =================================================================

-- Tabel utama untuk menyimpan informasi produk.
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    category_id INTEGER REFERENCES categories(id) ON DELETE SET NULL,
    description TEXT,
    terms_and_conditions TEXT,
    price_member DECIMAL(10, 2) NOT NULL,
    price_reseller DECIMAL(10, 2) NOT NULL,
    stock_type stock_type NOT NULL,
    stock_quantity INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tabel khusus untuk produk dengan stok tunggal (misal: voucher).
CREATE TABLE product_details (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    detail_data TEXT NOT NULL,
    is_sold BOOLEAN NOT NULL DEFAULT FALSE,
    sold_to_user_id BIGINT REFERENCES users(telegram_id) ON DELETE SET NULL,
    sold_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- =================================================================
-- 4. TABEL TRANSAKSI & KEUANGAN
-- =================================================================

-- Mencatat setiap pembelian produk.
CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(telegram_id),
    product_id INTEGER NOT NULL REFERENCES products(id),
    amount DECIMAL(10, 2) NOT NULL,
    payment_method payment_method NOT NULL,
    status transaction_status NOT NULL DEFAULT 'pending',
    payment_gateway_ref VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Mencatat riwayat pengisian saldo.
CREATE TABLE deposits (
    id SERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(telegram_id),
    amount DECIMAL(10, 2) NOT NULL,
    payment_method payment_method NOT NULL,
    status deposit_status NOT NULL DEFAULT 'pending',
    payment_gateway_ref VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- =================================================================
-- 5. TABEL BROADCAST & PESAN
-- =================================================================

-- Menyimpan jadwal pesan broadcast.
CREATE TABLE broadcast_schedules (
    id SERIAL PRIMARY KEY,
    target_role broadcast_target NOT NULL,
    message_content TEXT NOT NULL,
    content_type VARCHAR(20) NOT NULL DEFAULT 'text',
    file_id VARCHAR(255),
    parse_mode VARCHAR(10) DEFAULT 'HTML',
    scheduled_at TIMESTAMPTZ NOT NULL,
    status broadcast_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- =================================================================
-- 6. INDEKS UNTUK PERFORMA
-- Meningkatkan kecepatan query pada kolom yang sering digunakan.
-- =================================================================

CREATE INDEX ON users (telegram_id);
CREATE INDEX ON transactions (user_id, status);
CREATE INDEX ON product_details (product_id, is_sold);
CREATE INDEX ON broadcast_schedules (status, scheduled_at);


-- =================================================================
-- 7. DATA AWAL (SEEDING)
-- Mengisi tabel dengan data default yang diperlukan agar bot bisa berjalan.
-- =================================================================

-- Pengaturan Awal Bot
INSERT INTO bot_settings (setting_key, setting_value) VALUES
('access_mode', 'public'), -- 'public' atau 'private'
('qris_gateway_api_key', ''), -- Isi dengan API Key payment gateway
('google_drive_backup_folder_id', ''); -- Isi dengan ID Folder Google Drive untuk backup

-- Template Pesan Awal
-- Anda bisa mengubah pesan-pesan ini kapan saja melalui bot.
INSERT INTO message_templates (template_key, content, parse_mode, content_type) VALUES
('welcome_message', '<b>Halo {{.User.FirstName}}! 👋</b>.

<blockquote><b>📋 Informasi Akun Anda:</b>
🧿 ID Telegram: <code>{{.User.TelegramID}}</code>
🧿 Username: <code>@{{.User.Username}}</code>
🧿 Role: <code>{{.User.Role}}</code>
🧿 Saldo: <b>Rp {{.User.Balance}}</b>
🧿 Nama Depan: <code>{{.User.FirstName}}</code>
🧿 Nama Belakang: <code>{{.User.LastName}}</code></blockquote>

<blockquote><b>📊 Statistik Bot:</b>
🧿 Total User Terdaftar: <b>{{.TotalUsers}}</b>
🧿 Total Transaksi: <b>{{.TotalOrders}}</b>
🧿 Latensi Server: <code>{{.Latency}}</code></blockquote>

<b>📌 Pilih menu di bawah untuk melanjutkan:</b>', 'HTML', 'text'),

('welcome_admin_message', '<b>Selamat datang, Admin! 👑</b>

<blockquote><b>📋 Informasi Akun Anda:</b>
🧿 ID Telegram: <code>{{.User.TelegramID}}</code>
🧿 Username: <code>@{{.User.Username}}</code>
🧿 Role: <code>{{.User.Role}}</code>
🧿 Saldo: <b>Rp {{.User.Balance}}</b></blockquote>

<b>📊 Statistik Bot:</b>
<blockquote>🧿 Total User Terdaftar: <b>{{.TotalUsers}}</b>
🧿 Total Transaksi: <b>{{.TotalOrders}}</b>
🧿 Latensi Server: <code>{{.Latency}}</code></blockquote>

<b>📌 Pilih menu di bawah untuk mengelola bot:</b>', 'HTML', 'text'),

('information_message', '<b>Informasi Toko:</b>
- Jam Operasional: 08:00 - 22:00 WIB
- Pembayaran: Saldo Bot & QRIS
- Garansi: 7 hari untuk produk sharing', 'HTML', 'text'),

('purchase_success', '<b>✅ Pembelian Berhasil!</b>
Detail produk Anda telah dikirim. 
Terima kasih telah berbelanja!', 'HTML', 'text'),

('deposit_success', '<b>✅ Deposit Berhasil!</b>
Saldo Anda telah bertambah. Gunakan /balance untuk mengecek saldo Anda.', 'HTML', 'text'),

('insufficient_balance', '<b>❌ Saldo Tidak Mencukupi</b>
Silakan lakukan deposit terlebih dahulu dengan cara /deposit.', 'HTML', 'text'),

('product_not_found', '<b>❌ Produk Tidak Ditemukan</b>
Mohon periksa kembali ID produk yang Anda masukkan.', 'HTML', 'text'),

('access_denied_private', '<b>⛔ Akses Ditolak</b>
Bot ini dalam mode privat. Silakan daftar terlebih dahulu ke admin untuk mendapatkan akses.', 'HTML', 'text'),

('onboarding_reseller', 'Selamat! Anda sekarang adalah Reseller. Anda akan mendapatkan harga khusus untuk setiap produk.', 'HTML', 'text'),

('transaction_pending_qris', '<b>🕐 Menunggu Pembayaran</b>
silakan lakukan pembayaran menggunakan QRIS berikut sebelum batas waktu:
{qr_image}
Jumlah: <code>Rp {amount}</code>', 'HTML', 'text')
ON CONFLICT (template_key) DO UPDATE SET
    content = EXCLUDED.content,
    parse_mode = EXCLUDED.parse_mode,
    content_type = EXCLUDED.content_type;