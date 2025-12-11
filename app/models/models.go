// app/models/models.go
package models

import (
    "database/sql/driver"
    "time"
)

// Custom Types (Enums) untuk memastikan konsistensi data
type UserRole string
type StockType string
type PaymentMethod string
type TransactionStatus string
type DepositStatus string
type BroadcastStatus string
type BroadcastTarget string

const (
    MemberRole   UserRole = "member"
    ResellerRole UserRole = "reseller"
    AdminRole    UserRole = "admin"
)

const (
    MultiStock  StockType = "multi"
    SingleStock StockType = "single"
)

const (
    BalancePayment    PaymentMethod = "balance"
    QrisGatewayPayment PaymentMethod = "qris_gateway"
)

const (
    TransactionPending TransactionStatus = "pending"
    TransactionSuccess TransactionStatus = "success"
    TransactionFailed  TransactionStatus = "failed"
    TransactionExpired TransactionStatus = "expired"
)

const (
    DepositPending DepositStatus = "pending"
    DepositSuccess DepositStatus = "success"
    DepositFailed  DepositStatus = "failed"
)

const (
    BroadcastPending BroadcastStatus = "pending"
    BroadcastSent    BroadcastStatus = "sent"
    BroadcastFailed  BroadcastStatus = "failed"
)

const (
    TargetAll      BroadcastTarget = "all"
    TargetMember   BroadcastTarget = "member"
    TargetReseller BroadcastTarget = "reseller"
)

// Implementasi driver.Valuer dan sql.Scanner untuk custom types
func (e *UserRole) Scan(value interface{}) error {
    *e = UserRole(value.([]byte))
    return nil
}
func (e UserRole) Value() (driver.Value, error) {
    return string(e), nil
}
// ... lakukan hal yang sama untuk semua custom types lainnya (StockType, PaymentMethod, dll.) untuk memudahkan interaksi dengan DB

// Struct untuk setiap tabel
type User struct {
    ID        int64        `json:"id" db:"id"`
    TelegramID int64       `json:"telegram_id" db:"telegram_id"`
    Username  *string      `json:"username" db:"username"`
    FirstName *string      `json:"first_name" db:"first_name"`
    LastName  *string      `json:"last_name" db:"last_name"`
    Role      UserRole     `json:"role" db:"role"`
    Balance   float64      `json:"balance" db:"balance"`
    IsActive  bool         `json:"is_active" db:"is_active"`
    CreatedAt time.Time    `json:"created_at" db:"created_at"`
    UpdatedAt time.Time    `json:"updated_at" db:"updated_at"`
}

type Category struct {
    ID          int       `json:"id" db:"id"`
    Name        string    `json:"name" db:"name"`
    Description *string   `json:"description" db:"description"`
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Product struct {
    ID                  int         `json:"id" db:"id"`
    Name                string      `json:"name" db:"name"`
    CategoryID          *int        `json:"category_id" db:"category_id"`
    Description         *string     `json:"description" db:"description"`
    TermsAndConditions  *string     `json:"terms_and_conditions" db:"terms_and_conditions"`
    PriceMember         float64     `json:"price_member" db:"price_member"`
    PriceReseller       float64     `json:"price_reseller" db:"price_reseller"`
    StockType           StockType   `json:"stock_type" db:"stock_type"`
    StockQuantity       int         `json:"stock_quantity" db:"stock_quantity"`
    IsActive            bool        `json:"is_active" db:"is_active"`
    CreatedAt           time.Time   `json:"created_at" db:"created_at"`
    UpdatedAt           time.Time   `json:"updated_at" db:"updated_at"`
    Category            *Category   `json:"category,omitempty"` // Untuk join
}

type ProductDetail struct {
    ID          int       `json:"id" db:"id"`
    ProductID   int       `json:"product_id" db:"product_id"`
    DetailData  string    `json:"detail_data" db:"detail_data"`
    IsSold      bool      `json:"is_sold" db:"is_sold"`
    SoldToUserID *int64   `json:"sold_to_user_id" db:"sold_to_user_id"`
    SoldAt      *time.Time `json:"sold_at" db:"sold_at"`
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Transaction struct {
    ID                int64             `json:"id" db:"id"`
    UserID            int64             `json:"user_id" db:"user_id"`
    ProductID         int               `json:"product_id" db:"product_id"`
    Amount            float64           `json:"amount" db:"amount"`
    PaymentMethod     PaymentMethod     `json:"payment_method" db:"payment_method"`
    Status            TransactionStatus `json:"status" db:"status"`
    PaymentGatewayRef *string           `json:"payment_gateway_ref" db:"payment_gateway_ref"`
    CreatedAt         time.Time         `json:"created_at" db:"created_at"`
    UpdatedAt         time.Time         `json:"updated_at" db:"updated_at"`
    Product           *Product          `json:"product,omitempty"` // Untuk join
}

type Deposit struct {
    ID                int64         `json:"id" db:"id"`
    UserID            int64         `json:"user_id" db:"user_id"`
    Amount            float64       `json:"amount" db:"amount"`
    PaymentMethod     PaymentMethod `json:"payment_method" db:"payment_method"`
    Status            DepositStatus `json:"status" db:"status"`
    PaymentGatewayRef *string       `json:"payment_gateway_ref" db:"payment_gateway_ref"`
    CreatedAt         time.Time     `json:"created_at" db:"created_at"`
    UpdatedAt         time.Time     `json:"updated_at" db:"updated_at"`
}

type MessageTemplate struct {
    ID         int       `json:"id" db:"id"`
    TemplateKey string   `json:"template_key" db:"template_key"`
    Content    string    `json:"content" db:"content"`
    ParseMode  *string   `json:"parse_mode" db:"parse_mode"`
    ContentType *string  `json:"content_type" db:"content_type"`
    FileID     *string   `json:"file_id" db:"file_id"`
    UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type BroadcastSchedule struct {
    ID             int64             `json:"id" db:"id"`
    TargetRole     BroadcastTarget   `json:"target_role" db:"target_role"`
    MessageContent string            `json:"message_content" db:"message_content"`
    ContentType    string            `json:"content_type" db:"content_type"`
    FileID         *string           `json:"file_id" db:"file_id"`
    ParseMode      *string           `json:"parse_mode" db:"parse_mode"`
    ScheduledAt    time.Time         `json:"scheduled_at" db:"scheduled_at"`
    Status         BroadcastStatus   `json:"status" db:"status"`
    CreatedAt      time.Time         `json:"created_at" db:"created_at"`
}

type BotSetting struct {
    ID           int       `json:"id" db:"id"`
    SettingKey   string    `json:"setting_key" db:"setting_key"`
    SettingValue string    `json:"setting_value" db:"setting_value"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}