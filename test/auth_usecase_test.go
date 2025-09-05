package test

import (
	"context"
	"testing"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"github.com/samObot19/salary-advance-loan-service/internal/usecase"
	"github.com/samObot19/salary-advance-loan-service/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockUserRepository is a mock implementation of UserRepositoryInterface
type MockUserRepository struct {
	mock.Mock
}

// Ensure MockUserRepository implements UserRepositoryInterface
var _ repository.UserRepositoryInterface = (*MockUserRepository)(nil)

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func TestAuthUsecase_SignUp(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authUsecase := usecase.NewAuthUsecase(mockRepo)

	tests := []struct {
		name        string
		username    string
		password    string
		role        string
		setupMock   func()
		expectError bool
	}{
		{
			name:     "successful signup",
			username: "testuser",
			password: "password123",
			role:     "admin",
			setupMock: func() {
				mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
			},
			expectError: false,
		},
		{
			name:     "signup with invalid role",
			username: "testuser",
			password: "password123",
			role:     "invalid_role",
			setupMock: func() {
				mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(gorm.ErrInvalidData)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setupMock()

			err := authUsecase.SignUp(context.Background(), tt.username, tt.password, tt.role)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestAuthUsecase_Login(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authUsecase := usecase.NewAuthUsecase(mockRepo)

	tests := []struct {
		name        string
		username    string
		password    string
		setupMock   func()
		expectError bool
	}{
		{
			name:     "successful login",
			username: "testuser",
			password: "password123",
			setupMock: func() {
				user := &domain.User{
					Username: "testuser",
					Password: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", // bcrypt hash of "password123"
					Role:     "admin",
				}
				mockRepo.On("GetByUsername", mock.Anything, "testuser").Return(user, nil)
			},
			expectError: false,
		},
		{
			name:     "login with invalid credentials",
			username: "testuser",
			password: "wrongpassword",
			setupMock: func() {
				user := &domain.User{
					Username: "testuser",
					Password: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", // bcrypt hash of "password123"
					Role:     "admin",
				}
				mockRepo.On("GetByUsername", mock.Anything, "testuser").Return(user, nil)
			},
			expectError: true,
		},
		{
			name:     "login with non-existent user",
			username: "nonexistent",
			password: "password123",
			setupMock: func() {
				mockRepo.On("GetByUsername", mock.Anything, "nonexistent").Return(nil, gorm.ErrRecordNotFound)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setupMock()

			token, err := authUsecase.Login(context.Background(), tt.username, tt.password)

			if tt.expectError {
				assert.Error(t, err)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
