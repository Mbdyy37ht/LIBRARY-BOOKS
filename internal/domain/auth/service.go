package auth

import (
	"context"
	"errors"
	"time"

	"github.com/rizkyalamsyah_dev/library-golang/pkg/logger"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailAlreadyExists = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Register - business logic untuk register user baru
func (s *Service) Register(ctx context.Context, name, email, password string) (*User, error) {
	logger.WithField("email", email).Debug("Attempting to register new user")

	// 1. Check if email already exists
	existing, _ := s.repo.FindByEmail(ctx, email)
	if existing != nil {
		logger.WithField("email", email).Warn("Registration failed: email already exists")
		return nil, ErrEmailAlreadyExists
	}

	// 2. Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		logger.WithError(err).Error("Failed to hash password")
		return nil, err
	}

	// 3. Create user entity
	user := &User{
		Name:      name,
		Email:     email,
		Password:  string(hashedPassword),
		Role:      RoleUser, // Default role adalah user
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 4. Save to database
	if err := s.repo.Create(ctx, user); err != nil {
		logger.WithError(err).Error("Failed to create user in database")
		return nil, err
	}

	// Clear password before returning
	user.ClearPassword()

	logger.WithFields(logrus.Fields{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
	}).Info("User registered successfully")

	return user, nil
}

// Login - business logic untuk authenticate user
func (s *Service) Login(ctx context.Context, email, password string) (*User, error) {
	logger.WithField("email", email).Debug("Attempting to login user")

	// 1. Find user by email
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil || user == nil {
		logger.WithField("email", email).Warn("Login failed: invalid credentials")
		return nil, ErrInvalidCredentials
	}

	// 2. Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		logger.WithField("email", email).Warn("Login failed: invalid password")
		return nil, ErrInvalidCredentials
	}

	// Clear password before returning
	user.ClearPassword()

	logger.WithFields(logrus.Fields{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
	}).Info("User logged in successfully")

	return user, nil
}


// GetUserByID - get user by ID
func (s *Service) GetUserByID(ctx context.Context, id int64) (*User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil || user == nil {
		return nil, ErrUserNotFound
	}

	user.ClearPassword()
	return user, nil
}
