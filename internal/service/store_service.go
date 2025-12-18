package service

import (
	"context"
	"fmt"

	"github.com/mercadosur/mercadosur-app/internal/domain"
	"github.com/rs/zerolog"
)

// StoreService define las operaciones de negocio para tiendas
type StoreService interface {
	CreateStore(ctx context.Context, store *domain.Store) error
	GetStoreByID(ctx context.Context, id string) (*domain.Store, error)
	GetStoreByUserID(ctx context.Context, userID string) (*domain.Store, error)
	UpdateStore(ctx context.Context, store *domain.Store) error
	DeleteStore(ctx context.Context, id string) error
	ListStores(ctx context.Context, filters domain.StoreFilters, limit, offset int) ([]*domain.Store, error)
	UpdateVerificationStatus(ctx context.Context, id string, status domain.StoreVerificationStatus) error
}

type storeService struct {
	storeRepo domain.StoreRepository
	logger    *zerolog.Logger
}

func NewStoreService(storeRepo domain.StoreRepository, logger *zerolog.Logger) StoreService {
	return &storeService{
		storeRepo: storeRepo,
		logger:    logger,
	}
}

func (s *storeService) CreateStore(ctx context.Context, store *domain.Store) error {
	// Verificar que el usuario no tenga una tienda existente
	existingStore, err := s.storeRepo.GetByUserID(ctx, store.UserID.String())
	if err == nil && existingStore != nil {
		return fmt.Errorf("user already has a store")
	}

	// Crear tienda
	if err := s.storeRepo.Create(ctx, store); err != nil {
		s.logger.Error().Err(err).Str("user_id", store.UserID.String()).Msg("Failed to create store")
		return fmt.Errorf("failed to create store: %w", err)
	}

	s.logger.Info().Str("store_id", store.ID.String()).Str("user_id", store.UserID.String()).Msg("Store created successfully")
	return nil
}

func (s *storeService) GetStoreByID(ctx context.Context, id string) (*domain.Store, error) {
	store, err := s.storeRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error().Err(err).Str("store_id", id).Msg("Failed to get store by ID")
		return nil, fmt.Errorf("store not found")
	}

	return store, nil
}

func (s *storeService) GetStoreByUserID(ctx context.Context, userID string) (*domain.Store, error) {
	store, err := s.storeRepo.GetByUserID(ctx, userID)
	if err != nil {
		s.logger.Error().Err(err).Str("user_id", userID).Msg("Failed to get store by user ID")
		return nil, fmt.Errorf("store not found")
	}

	return store, nil
}

func (s *storeService) UpdateStore(ctx context.Context, store *domain.Store) error {
	// Verificar que la tienda existe
	existingStore, err := s.storeRepo.GetByID(ctx, store.ID.String())
	if err != nil {
		return fmt.Errorf("store not found")
	}

	// Mantener algunos campos inmutables
	store.UserID = existingStore.UserID
	store.CreatedAt = existingStore.CreatedAt

	if err := s.storeRepo.Update(ctx, store); err != nil {
		s.logger.Error().Err(err).Str("store_id", store.ID.String()).Msg("Failed to update store")
		return fmt.Errorf("failed to update store: %w", err)
	}

	s.logger.Info().Str("store_id", store.ID.String()).Msg("Store updated successfully")
	return nil
}

func (s *storeService) DeleteStore(ctx context.Context, id string) error {
	// Verificar que la tienda existe
	if _, err := s.storeRepo.GetByID(ctx, id); err != nil {
		return fmt.Errorf("store not found")
	}

	if err := s.storeRepo.Delete(ctx, id); err != nil {
		s.logger.Error().Err(err).Str("store_id", id).Msg("Failed to delete store")
		return fmt.Errorf("failed to delete store: %w", err)
	}

	s.logger.Info().Str("store_id", id).Msg("Store deleted successfully")
	return nil
}

func (s *storeService) ListStores(ctx context.Context, filters domain.StoreFilters, limit, offset int) ([]*domain.Store, error) {
	stores, err := s.storeRepo.List(ctx, filters, limit, offset)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to list stores")
		return nil, fmt.Errorf("failed to list stores: %w", err)
	}

	return stores, nil
}

func (s *storeService) UpdateVerificationStatus(ctx context.Context, id string, status domain.StoreVerificationStatus) error {
	// Verificar que la tienda existe
	if _, err := s.storeRepo.GetByID(ctx, id); err != nil {
		return fmt.Errorf("store not found")
	}

	if err := s.storeRepo.UpdateVerificationStatus(ctx, id, status); err != nil {
		s.logger.Error().Err(err).Str("store_id", id).Str("status", string(status)).Msg("Failed to update verification status")
		return fmt.Errorf("failed to update verification status: %w", err)
	}

	s.logger.Info().Str("store_id", id).Str("status", string(status)).Msg("Store verification status updated successfully")
	return nil
}