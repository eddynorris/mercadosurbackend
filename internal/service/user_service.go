package service

import (
	"context"
	"fmt"

	"github.com/mercadosur/mercadosur-app/internal/domain"
	"github.com/rs/zerolog"
)

// UserService define las operaciones de negocio para usuarios
type UserService interface {
	CreateUser(ctx context.Context, user *domain.User) error
	GetUserByID(ctx context.Context, id string) (*domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	UpdateUser(ctx context.Context, user *domain.User) error
	DeleteUser(ctx context.Context, id string) error
	ListUsers(ctx context.Context, limit, offset int) ([]*domain.User, error)
}

type userService struct {
	userRepo domain.UserRepository
	logger   *zerolog.Logger
}

func NewUserService(userRepo domain.UserRepository, logger *zerolog.Logger) UserService {
	return &userService{
		userRepo: userRepo,
		logger:   logger,
	}
}

func (s *userService) CreateUser(ctx context.Context, user *domain.User) error {
	// Verificar si el email ya existe
	existingUser, err := s.userRepo.GetByEmail(ctx, user.Email)
	if err == nil && existingUser != nil {
		return fmt.Errorf("email already exists")
	}

	// Crear usuario
	if err := s.userRepo.Create(ctx, user); err != nil {
		s.logger.Error().Err(err).Str("email", user.Email).Msg("Failed to create user")
		return fmt.Errorf("failed to create user: %w", err)
	}

	s.logger.Info().Str("user_id", user.ID.String()).Str("email", user.Email).Msg("User created successfully")
	return nil
}

func (s *userService) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error().Err(err).Str("user_id", id).Msg("Failed to get user by ID")
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

func (s *userService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		s.logger.Error().Err(err).Str("email", email).Msg("Failed to get user by email")
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

func (s *userService) UpdateUser(ctx context.Context, user *domain.User) error {
	// Verificar que el usuario existe
	existingUser, err := s.userRepo.GetByID(ctx, user.ID.String())
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Mantener algunos campos inmutables
	user.CreatedAt = existingUser.CreatedAt

	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error().Err(err).Str("user_id", user.ID.String()).Msg("Failed to update user")
		return fmt.Errorf("failed to update user: %w", err)
	}

	s.logger.Info().Str("user_id", user.ID.String()).Msg("User updated successfully")
	return nil
}

func (s *userService) DeleteUser(ctx context.Context, id string) error {
	// Verificar que el usuario existe
	if _, err := s.userRepo.GetByID(ctx, id); err != nil {
		return fmt.Errorf("user not found")
	}

	if err := s.userRepo.Delete(ctx, id); err != nil {
		s.logger.Error().Err(err).Str("user_id", id).Msg("Failed to delete user")
		return fmt.Errorf("failed to delete user: %w", err)
	}

	s.logger.Info().Str("user_id", id).Msg("User deleted successfully")
	return nil
}

func (s *userService) ListUsers(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	users, err := s.userRepo.List(ctx, limit, offset)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to list users")
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return users, nil
}