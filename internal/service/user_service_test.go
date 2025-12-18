package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/mercadosur/mercadosur-app/internal/domain"
	"github.com/rs/zerolog"
)

// MockUserRepository es un mock simple del repositorio de usuarios
type MockUserRepository struct {
	users map[string]*domain.User
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[string]*domain.User),
	}
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
	m.users[user.ID.String()] = user
	return nil
}

func (m *MockUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *MockUserRepository) Update(ctx context.Context, user *domain.User) error {
	if _, exists := m.users[user.ID.String()]; !exists {
		return errors.New("user not found")
	}
	m.users[user.ID.String()] = user
	return nil
}

func (m *MockUserRepository) Delete(ctx context.Context, id string) error {
	if _, exists := m.users[id]; !exists {
		return errors.New("user not found")
	}
	delete(m.users, id)
	return nil
}

func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	users := make([]*domain.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func TestUserService_CreateUser(t *testing.T) {
	logger := zerolog.New(nil)
	mockRepo := NewMockUserRepository()
	service := NewUserService(mockRepo, &logger)

	tests := []struct {
		name          string
		user          *domain.User
		setupMock     func()
		expectedError bool
		errorMessage  string
	}{
		{
			name: "successful user creation",
			user: &domain.User{
				Email:     "test@example.com",
				FirstName: "John",
				LastName:  "Doe",
				Role:      domain.UserRoleBuyer,
			},
			setupMock: func() {
				// No existing user
			},
			expectedError: false,
		},
		{
			name: "email already exists",
			user: &domain.User{
				Email:     "existing@example.com",
				FirstName: "Jane",
				LastName:  "Smith",
				Role:      domain.UserRoleSeller,
			},
			setupMock: func() {
				// Create existing user
				existingUser := &domain.User{
					ID:    uuid.New(),
					Email: "existing@example.com",
				}
				mockRepo.Create(context.Background(), existingUser)
			},
			expectedError: true,
			errorMessage:  "email already exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset mock
			mockRepo.users = make(map[string]*domain.User)
			tt.setupMock()

			err := service.CreateUser(context.Background(), tt.user)

			if tt.expectedError {
				if err == nil {
					t.Errorf("expected error but got none")
				} else if err.Error() != tt.errorMessage {
					t.Errorf("expected error message '%s', got '%s'", tt.errorMessage, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestUserService_GetUserByID(t *testing.T) {
	logger := zerolog.New(nil)
	mockRepo := NewMockUserRepository()
	service := NewUserService(mockRepo, &logger)

	tests := []struct {
		name          string
		userID        string
		setupMock     func()
		expectedError bool
	}{
		{
			name:   "successful user retrieval",
			userID: "123e4567-e89b-12d3-a456-426614174000",
			setupMock: func() {
				user := &domain.User{
					ID:    uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"),
					Email: "test@example.com",
				}
				mockRepo.Create(context.Background(), user)
			},
			expectedError: false,
		},
		{
			name:   "user not found",
			userID: "non-existent-id",
			setupMock: func() {
				// No user created
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset mock
			mockRepo.users = make(map[string]*domain.User)
			tt.setupMock()

			user, err := service.GetUserByID(context.Background(), tt.userID)

			if tt.expectedError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				if user != nil {
					t.Errorf("expected nil user but got one")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if user == nil {
					t.Errorf("expected user but got nil")
				}
			}
		})
	}
}

func TestUserService_UpdateUser(t *testing.T) {
	logger := zerolog.New(nil)
	mockRepo := NewMockUserRepository()
	service := NewUserService(mockRepo, &logger)

	userID := "123e4567-e89b-12d3-a456-426614174000"
	existingUser := &domain.User{
		ID:    uuid.MustParse(userID),
		Email: "existing@example.com",
	}

	updateUser := &domain.User{
		ID:        uuid.MustParse(userID),
		FirstName: "Updated",
		LastName:  "Name",
	}

	tests := []struct {
		name          string
		user          *domain.User
		setupMock     func()
		expectedError bool
	}{
		{
			name: "successful user update",
			user: updateUser,
			setupMock: func() {
				mockRepo.Create(context.Background(), existingUser)
			},
			expectedError: false,
		},
		{
			name: "user not found",
			user: updateUser,
			setupMock: func() {
				// No user created
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset mock
			mockRepo.users = make(map[string]*domain.User)
			tt.setupMock()

			err := service.UpdateUser(context.Background(), tt.user)

			if tt.expectedError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}