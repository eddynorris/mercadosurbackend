package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/mercadosur/mercadosur-app/internal/domain"
	"github.com/supabase-community/supabase-go"
)

type storeRepository struct {
	supabase *supabase.Client
	table    string
}

func NewStoreRepository(supabase *supabase.Client) domain.StoreRepository {
	return &storeRepository{
		supabase: supabase,
		table:    "stores",
	}
}

func (r *storeRepository) Create(ctx context.Context, store *domain.Store) error {
	_, _, err := r.supabase.From(r.table).
		Insert(store, false, "", "", "exact").
		Execute()
	
	if err != nil {
		return fmt.Errorf("failed to create store: %w", err)
	}

	return nil
}

func (r *storeRepository) GetByID(ctx context.Context, id string) (*domain.Store, error) {
	var stores []domain.Store
	
	_, err := r.supabase.From(r.table).
		Select("*", "exact", false).
		Eq("id", id).
		Single().
		ExecuteTo(&stores)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("store not found")
		}
		return nil, fmt.Errorf("failed to get store by id: %w", err)
	}

	if len(stores) == 0 {
		return nil, fmt.Errorf("store not found")
	}

	return &stores[0], nil
}

func (r *storeRepository) GetByUserID(ctx context.Context, userID string) (*domain.Store, error) {
	var stores []domain.Store
	
	_, err := r.supabase.From(r.table).
		Select("*", "exact", false).
		Eq("user_id", userID).
		Single().
		ExecuteTo(&stores)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("store not found")
		}
		return nil, fmt.Errorf("failed to get store by user id: %w", err)
	}

	if len(stores) == 0 {
		return nil, fmt.Errorf("store not found")
	}

	return &stores[0], nil
}

func (r *storeRepository) Update(ctx context.Context, store *domain.Store) error {
	_, _, err := r.supabase.From(r.table).
		Update(store, "", "exact").
		Eq("id", store.ID.String()).
		Execute()
	
	if err != nil {
		return fmt.Errorf("failed to update store: %w", err)
	}

	return nil
}

func (r *storeRepository) Delete(ctx context.Context, id string) error {
	_, _, err := r.supabase.From(r.table).
		Delete("", "exact").
		Eq("id", id).
		Execute()
	
	if err != nil {
		return fmt.Errorf("failed to delete store: %w", err)
	}

	return nil
}

func (r *storeRepository) List(ctx context.Context, filters domain.StoreFilters, limit, offset int) ([]*domain.Store, error) {
	query := r.supabase.From(r.table).
		Select("*", "exact", false).
		Range(offset, offset+limit-1, "")

	// Aplicar filtros
	if filters.IsVerified != nil {
		query = query.Eq("is_verified", fmt.Sprintf("%t", *filters.IsVerified))
	}
	if filters.Status != nil {
		query = query.Eq("verification_status", string(*filters.Status))
	}
	if filters.Search != nil && *filters.Search != "" {
		query = query.Or(fmt.Sprintf("name.ilike.*%s*,description.ilike.*%s*", *filters.Search, *filters.Search), "")
	}

	var stores []*domain.Store
	_, err := query.ExecuteTo(&stores)
	
	if err != nil {
		return nil, fmt.Errorf("failed to list stores: %w", err)
	}

	return stores, nil
}

func (r *storeRepository) UpdateVerificationStatus(ctx context.Context, id string, status domain.StoreVerificationStatus) error {
	_, _, err := r.supabase.From(r.table).
		Update(map[string]interface{}{
			"verification_status": status,
			"is_verified": status == domain.StoreVerificationApproved,
		}, "", "exact").
		Eq("id", id).
		Execute()
	
	if err != nil {
		return fmt.Errorf("failed to update verification status: %w", err)
	}

	return nil
}