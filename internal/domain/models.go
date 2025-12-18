package domain

import (
	"time"

	"github.com/google/uuid"
)

// User representa un usuario del sistema (comprador o vendedor)
type User struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Email       string     `json:"email" db:"email" validate:"required,email"`
	Phone       string     `json:"phone" db:"phone" validate:"required"`
	FirstName   string     `json:"first_name" db:"first_name" validate:"required"`
	LastName    string     `json:"last_name" db:"last_name" validate:"required"`
	Role        UserRole   `json:"role" db:"role" validate:"required,oneof=buyer seller admin"`
	IsVerified  bool       `json:"is_verified" db:"is_verified"`
	IsActive    bool       `json:"is_active" db:"is_active"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	LastLoginAt *time.Time `json:"last_login_at" db:"last_login_at"`
}

type UserRole string

const (
	UserRoleBuyer  UserRole = "buyer"
	UserRoleSeller UserRole = "seller"
	UserRoleAdmin  UserRole = "admin"
)

// Store representa una tienda/vendedor en la plataforma
type Store struct {
	ID                 uuid.UUID               `json:"id" db:"id"`
	UserID             uuid.UUID               `json:"user_id" db:"user_id" validate:"required"`
	Name               string                  `json:"name" db:"name" validate:"required,min=3,max=100"`
	Description        string                  `json:"description" db:"description" validate:"max=1000"`
	RUC                string                  `json:"ruc" db:"ruc" validate:"required,len=11"`
	Address            string                  `json:"address" db:"address" validate:"required"`
	Latitude           *float64                `json:"latitude" db:"latitude"`
	Longitude          *float64                `json:"longitude" db:"longitude"`
	Phone              string                  `json:"phone" db:"phone" validate:"required"`
	Email              string                  `json:"email" db:"email" validate:"required,email"`
	IsVerified         bool                    `json:"is_verified" db:"is_verified"`
	VerificationStatus StoreVerificationStatus `json:"verification_status" db:"verification_status"`
	Rating             float64                 `json:"rating" db:"rating"`
	TotalReviews       int                     `json:"total_reviews" db:"total_reviews"`
	CreatedAt          time.Time               `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time               `json:"updated_at" db:"updated_at"`
}

type StoreVerificationStatus string

const (
	StoreVerificationPending  StoreVerificationStatus = "pending"
	StoreVerificationApproved StoreVerificationStatus = "approved"
	StoreVerificationRejected StoreVerificationStatus = "rejected"
)

// Product representa un producto en el catálogo
type Product struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	StoreID     uuid.UUID       `json:"store_id" db:"store_id" validate:"required"`
	Name        string          `json:"name" db:"name" validate:"required,min=3,max=200"`
	Description string          `json:"description" db:"description" validate:"max=2000"`
	Category    ProductCategory `json:"category" db:"category" validate:"required"`
	Brand       string          `json:"brand" db:"brand" validate:"max=100"`
	SKU         string          `json:"sku" db:"sku" validate:"max=50"`
	Price       float64         `json:"price" db:"price" validate:"required,min=0"`
	Stock       int             `json:"stock" db:"stock" validate:"min=0"`
	MinStock    int             `json:"min_stock" db:"min_stock" validate:"min=0"`
	Images      []string        `json:"images" db:"images"`
	IsActive    bool            `json:"is_active" db:"is_active"`
	Weight      *float64        `json:"weight" db:"weight"`
	Dimensions  *Dimensions     `json:"dimensions" db:"dimensions"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

type Dimensions struct {
	Length float64 `json:"length" validate:"min=0"`
	Width  float64 `json:"width" validate:"min=0"`
	Height float64 `json:"height" validate:"min=0"`
}

type ProductCategory string

const (
	CategoryFood        ProductCategory = "food"
	CategoryClothing    ProductCategory = "clothing"
	CategoryElectronics ProductCategory = "electronics"
	CategoryHome        ProductCategory = "home"
	CategoryBeauty      ProductCategory = "beauty"
	CategorySports      ProductCategory = "sports"
	CategoryBooks       ProductCategory = "books"
	CategoryOther       ProductCategory = "other"
)

// Order representa una orden de compra
type Order struct {
	ID              uuid.UUID     `json:"id" db:"id"`
	UserID          uuid.UUID     `json:"user_id" db:"user_id" validate:"required"`
	StoreID         uuid.UUID     `json:"store_id" db:"store_id" validate:"required"`
	OrderNumber     string        `json:"order_number" db:"order_number" validate:"required"`
	Status          OrderStatus   `json:"status" db:"status" validate:"required"`
	TotalAmount     float64       `json:"total_amount" db:"total_amount" validate:"required,min=0"`
	Subtotal        float64       `json:"subtotal" db:"subtotal" validate:"required,min=0"`
	Tax             float64       `json:"tax" db:"tax" validate:"min=0"`
	ShippingCost    float64       `json:"shipping_cost" db:"shipping_cost" validate:"min=0"`
	PaymentMethod   PaymentMethod `json:"payment_method" db:"payment_method" validate:"required"`
	PaymentStatus   PaymentStatus `json:"payment_status" db:"payment_status" validate:"required"`
	ShippingAddress Address       `json:"shipping_address" db:"shipping_address" validate:"required"`
	Notes           string        `json:"notes" db:"notes" validate:"max=500"`
	CreatedAt       time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at" db:"updated_at"`
}

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusPaid       OrderStatus = "paid"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

type PaymentMethod string

const (
	PaymentMethodYape  PaymentMethod = "yape"
	PaymentMethodBypay PaymentMethod = "bypay"
	PaymentMethodCard  PaymentMethod = "card"
	PaymentMethodCash  PaymentMethod = "cash"
)

type PaymentStatus string

const (
	PaymentStatusPending  PaymentStatus = "pending"
	PaymentStatusPaid     PaymentStatus = "paid"
	PaymentStatusFailed   PaymentStatus = "failed"
	PaymentStatusRefunded PaymentStatus = "refunded"
)

type Address struct {
	Street     string   `json:"street" validate:"required"`
	City       string   `json:"city" validate:"required"`
	State      string   `json:"state" validate:"required"`
	PostalCode string   `json:"postal_code" validate:"required"`
	Country    string   `json:"country" validate:"required"`
	Latitude   *float64 `json:"latitude"`
	Longitude  *float64 `json:"longitude"`
}

// OrderItem representa un item dentro de una orden
type OrderItem struct {
	ID          uuid.UUID `json:"id" db:"id"`
	OrderID     uuid.UUID `json:"order_id" db:"order_id" validate:"required"`
	ProductID   uuid.UUID `json:"product_id" db:"product_id" validate:"required"`
	ProductName string    `json:"product_name" db:"product_name" validate:"required"`
	Quantity    int       `json:"quantity" db:"quantity" validate:"required,min=1"`
	UnitPrice   float64   `json:"unit_price" db:"unit_price" validate:"required,min=0"`
	TotalPrice  float64   `json:"total_price" db:"total_price" validate:"required,min=0"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// Review representa una reseña de un producto
type Review struct {
	ID         uuid.UUID `json:"id" db:"id"`
	OrderID    uuid.UUID `json:"order_id" db:"order_id" validate:"required"`
	ProductID  uuid.UUID `json:"product_id" db:"product_id" validate:"required"`
	UserID     uuid.UUID `json:"user_id" db:"user_id" validate:"required"`
	StoreID    uuid.UUID `json:"store_id" db:"store_id" validate:"required"`
	Rating     int       `json:"rating" db:"rating" validate:"required,min=1,max=5"`
	Comment    string    `json:"comment" db:"comment" validate:"max=1000"`
	Images     []string  `json:"images" db:"images"`
	IsVerified bool      `json:"is_verified" db:"is_verified"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// Expense representa un gasto del vendedor
type Expense struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	StoreID     uuid.UUID       `json:"store_id" db:"store_id" validate:"required"`
	Category    ExpenseCategory `json:"category" db:"category" validate:"required"`
	Description string          `json:"description" db:"description" validate:"required,max=200"`
	Amount      float64         `json:"amount" db:"amount" validate:"required,min=0"`
	Date        time.Time       `json:"date" db:"date" validate:"required"`
	Receipt     *string         `json:"receipt" db:"receipt"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

type ExpenseCategory string

const (
	ExpenseCategoryRent      ExpenseCategory = "rent"
	ExpenseCategoryUtilities ExpenseCategory = "utilities"
	ExpenseCategoryInventory ExpenseCategory = "inventory"
	ExpenseCategoryTransport ExpenseCategory = "transport"
	ExpenseCategoryMarketing ExpenseCategory = "marketing"
	ExpenseCategoryOther     ExpenseCategory = "other"
)

// VerificationDocument representa documentos de verificación del vendedor
type VerificationDocument struct {
	ID          uuid.UUID                `json:"id" db:"id"`
	StoreID     uuid.UUID                `json:"store_id" db:"store_id" validate:"required"`
	Type        VerificationDocumentType `json:"type" db:"type" validate:"required"`
	FileURL     string                   `json:"file_url" db:"file_url" validate:"required"`
	Status      DocumentStatus           `json:"status" db:"status" validate:"required"`
	ReviewedBy  *uuid.UUID               `json:"reviewed_by" db:"reviewed_by"`
	ReviewedAt  *time.Time               `json:"reviewed_at" db:"reviewed_at"`
	ReviewNotes *string                  `json:"review_notes" db:"review_notes"`
	CreatedAt   time.Time                `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at" db:"updated_at"`
}

type VerificationDocumentType string

const (
	DocumentTypeDNI     VerificationDocumentType = "dni"
	DocumentTypeRUC     VerificationDocumentType = "ruc"
	DocumentTypeReceipt VerificationDocumentType = "receipt"
	DocumentTypePhoto   VerificationDocumentType = "photo"
)

type DocumentStatus string

const (
	DocumentStatusPending  DocumentStatus = "pending"
	DocumentStatusApproved DocumentStatus = "approved"
	DocumentStatusRejected DocumentStatus = "rejected"
)
