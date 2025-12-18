package domain

import (
	"context"
	"time"
)

// UserRepository define las operaciones para gestionar usuarios
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int) ([]*User, error)
}

// StoreRepository define las operaciones para gestionar tiendas
type StoreRepository interface {
	Create(ctx context.Context, store *Store) error
	GetByID(ctx context.Context, id string) (*Store, error)
	GetByUserID(ctx context.Context, userID string) (*Store, error)
	Update(ctx context.Context, store *Store) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filters StoreFilters, limit, offset int) ([]*Store, error)
	UpdateVerificationStatus(ctx context.Context, id string, status StoreVerificationStatus) error
}

// ProductRepository define las operaciones para gestionar productos
type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id string) (*Product, error)
	GetByStoreID(ctx context.Context, storeID string, limit, offset int) ([]*Product, error)
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filters ProductFilters, limit, offset int) ([]*Product, error)
	UpdateStock(ctx context.Context, id string, quantity int) error
	BulkCreate(ctx context.Context, products []*Product) error
}

// OrderRepository define las operaciones para gestionar órdenes
type OrderRepository interface {
	Create(ctx context.Context, order *Order, items []*OrderItem) error
	GetByID(ctx context.Context, id string) (*Order, error)
	GetByUserID(ctx context.Context, userID string, limit, offset int) ([]*Order, error)
	GetByStoreID(ctx context.Context, storeID string, limit, offset int) ([]*Order, error)
	UpdateStatus(ctx context.Context, id string, status OrderStatus) error
	UpdatePaymentStatus(ctx context.Context, id string, status PaymentStatus) error
	List(ctx context.Context, filters OrderFilters, limit, offset int) ([]*Order, error)
}

// OrderItemRepository define las operaciones para gestionar items de órdenes
type OrderItemRepository interface {
	Create(ctx context.Context, item *OrderItem) error
	GetByOrderID(ctx context.Context, orderID string) ([]*OrderItem, error)
	GetByProductID(ctx context.Context, productID string, limit, offset int) ([]*OrderItem, error)
}

// ReviewRepository define las operaciones para gestionar reseñas
type ReviewRepository interface {
	Create(ctx context.Context, review *Review) error
	GetByID(ctx context.Context, id string) (*Review, error)
	GetByProductID(ctx context.Context, productID string, limit, offset int) ([]*Review, error)
	GetByStoreID(ctx context.Context, storeID string, limit, offset int) ([]*Review, error)
	GetByUserIDAndProductID(ctx context.Context, userID, productID string) (*Review, error)
	Update(ctx context.Context, review *Review) error
	Delete(ctx context.Context, id string) error
}

// ExpenseRepository define las operaciones para gestionar gastos
type ExpenseRepository interface {
	Create(ctx context.Context, expense *Expense) error
	GetByID(ctx context.Context, id string) (*Expense, error)
	GetByStoreID(ctx context.Context, storeID string, limit, offset int) ([]*Expense, error)
	GetByDateRange(ctx context.Context, storeID string, startDate, endDate time.Time) ([]*Expense, error)
	Update(ctx context.Context, expense *Expense) error
	Delete(ctx context.Context, id string) error
}

// VerificationDocumentRepository define las operaciones para gestionar documentos de verificación
type VerificationDocumentRepository interface {
	Create(ctx context.Context, document *VerificationDocument) error
	GetByID(ctx context.Context, id string) (*VerificationDocument, error)
	GetByStoreID(ctx context.Context, storeID string) ([]*VerificationDocument, error)
	GetPending(ctx context.Context, limit, offset int) ([]*VerificationDocument, error)
	UpdateStatus(ctx context.Context, id string, status DocumentStatus, reviewedBy string, notes *string) error
	Delete(ctx context.Context, id string) error
}

// StoreFilters define los filtros para búsqueda de tiendas
type StoreFilters struct {
	IsVerified *bool
	Status     *StoreVerificationStatus
	Search     *string
}

// ProductFilters define los filtros para búsqueda de productos
type ProductFilters struct {
	StoreID    *string
	Category   *ProductCategory
	MinPrice   *float64
	MaxPrice   *float64
	InStock    *bool
	IsActive   *bool
	Search     *string
}

// OrderFilters define los filtros para búsqueda de órdenes
type OrderFilters struct {
	UserID        *string
	StoreID       *string
	Status        *OrderStatus
	PaymentStatus *PaymentStatus
	StartDate     *time.Time
	EndDate       *time.Time
}