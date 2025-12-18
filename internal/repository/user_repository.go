package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mercadosur/mercadosur-app/internal/domain"
	"github.com/supabase-community/supabase-go"
)

type userRepository struct {
	supabase *supabase.Client
	table    string
}

func NewUserRepository(supabase *supabase.Client) domain.UserRepository {
	return &userRepository{
		supabase: supabase,
		table:    "users",
	}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	user.ID = uuid.New()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	user.IsActive = true
	user.IsVerified = false

	_, _, err := r.supabase.From(r.table).
		Insert(user, false, "", "", "exact").
		Execute()
	
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var users []domain.User
	
	_, err := r.supabase.From(r.table).
		Select("*", "exact", false).
		Eq("id", id).
		Single().
		ExecuteTo(&users)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	if len(users) == 0 {
		return nil, fmt.Errorf("user not found")
	}

	return &users[0], nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var users []domain.User
	
	_, err := r.supabase.From(r.table).
		Select("*", "exact", false).
		Eq("email", email).
		Single().
		ExecuteTo(&users)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	if len(users) == 0 {
		return nil, fmt.Errorf("user not found")
	}

	return &users[0], nil
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	user.UpdatedAt = time.Now()

	_, _, err := r.supabase.From(r.table).
		Update(user, "", "exact").
		Eq("id", user.ID.String()).
		Execute()
	
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (r *userRepository) Delete(ctx context.Context, id string) error {
	_, _, err := r.supabase.From(r.table).
		Delete("", "exact").
		Eq("id", id).
		Execute()
	
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

func (r *userRepository) List(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	var users []*domain.User
	
	_, err := r.supabase.From(r.table).
		Select("*", "exact", false).
		Range(offset, offset+limit-1, "").
		Order("created_at", nil).
		ExecuteTo(&users)
	
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return users, nil
}