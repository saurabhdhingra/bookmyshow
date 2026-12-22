package services

import (
	"errors"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/yourusername/bookmyshow/config"
	"github.com/yourusername/bookmyshow/middleware"
	"github.com/yourusername/bookmyshow/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthService handles authentication operations
type AuthService struct {
	db     *gorm.DB
	config *config.Config
}

// NewAuthService creates a new auth service
func NewAuthService(db *gorm.DB, config *config.Config) *AuthService {
	return &AuthService{
		db:     db,
		config: config,
	}
}

// Login attempts to authenticate a user and returns a JWT token
func (s *AuthService) Login(email, password string) (string, *models.User, error) {
	var user models.User

	if result := s.db.Where("email = ?", email).First(&user); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return "", nil, errors.New("invalid email or password")
		}
		return "", nil, result.Error
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, errors.New("invalid email or password")
	}

	// Generate token
	token, err := s.generateToken(user)
	if err != nil {
		return "", nil, err
	}

	return token, &user, nil
}

// Register creates a new user account
func (s *AuthService) Register(name, email, password string) (*models.User, error) {
	// Check if email already exists
	var count int64
	s.db.Model(&models.User{}).Where("email = ?", email).Count(&count)
	if count > 0 {
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := models.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
		Role:     models.RoleUser, // Default role for new users
	}

	if result := s.db.Create(&user); result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

// PromoteUserToAdmin promotes a user to admin role
func (s *AuthService) PromoteUserToAdmin(userID uint) error {
	result := s.db.Model(&models.User{}).Where("id = ?", userID).Update("role", models.RoleAdmin)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("user not found")
	}

	return nil
}

// generateToken generates a JWT token for the user
func (s *AuthService) generateToken(user models.User) (string, error) {
	// Set token expiration
	expirationTime := time.Now().Add(s.config.JWTExpiration)

	// Create the JWT claims
	claims := &middleware.Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
		},
	}

	// Create token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Generate the signed token
	tokenString, err := token.SignedString([]byte(s.config.JWTSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// GetUserByID fetches a user by primary key.
func (s *AuthService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserCount returns the total number of registered users.
func (s *AuthService) GetUserCount() (int64, error) {
	var count int64
	err := s.db.Model(&models.User{}).Count(&count).Error
	return count, err
}
