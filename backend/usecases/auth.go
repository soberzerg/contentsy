package usecases

import (
	"errors"
	"time"

	"contentsy/models"
	"contentsy/repositories"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidInput   = errors.New("invalid input")
	ErrConflict       = errors.New("conflict")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrNotFound       = errors.New("not found")
	ErrAccessExpired  = errors.New("access expired")
	ErrAccessRevoked  = errors.New("access revoked")
)

type AuthUseCase struct {
	userRepo   repositories.UserRepository
	jwtSecret  string
}

func NewAuthUseCase(userRepo repositories.UserRepository, jwtSecret string) *AuthUseCase {
	return &AuthUseCase{userRepo: userRepo, jwtSecret: jwtSecret}
}

type RegisterInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  *models.User `json:"user"`
}

func (uc *AuthUseCase) SetupStatus() (bool, error) {
	count, err := uc.userRepo.Count()
	if err != nil {
		return false, err
	}
	return count == 0, nil
}

func (uc *AuthUseCase) Register(input RegisterInput) (*AuthResponse, error) {
	if input.Email == "" || input.Password == "" || input.Name == "" {
		return nil, ErrInvalidInput
	}

	// Check if user exists
	existing, _ := uc.userRepo.GetByEmail(input.Email)
	if existing != nil && existing.ID != 0 {
		return nil, ErrConflict
	}

	// Check if this is the first user (becomes admin)
	count, _ := uc.userRepo.Count()
	role := "user"
	accessStatus := "trialing"
	accessSource := "manual"

	if count == 0 {
		role = "admin"
		accessStatus = "active"
		accessSource = "bootstrap"
	}

	user := &models.User{
		Email:         input.Email,
		Password:     input.Password,
		Name:         input.Name,
		Role:         role,
		AccessStatus: accessStatus,
		AccessSource: &accessSource,
	}

	if err := user.HashPassword(); err != nil {
		return nil, err
	}

	if err := uc.userRepo.Create(user); err != nil {
		return nil, err
	}

	token, err := uc.generateToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{Token: token, User: user}, nil
}

func (uc *AuthUseCase) Login(input LoginInput) (*AuthResponse, error) {
	if input.Email == "" || input.Password == "" {
		return nil, ErrInvalidInput
	}

	user, err := uc.userRepo.GetByEmail(input.Email)
	if err != nil || user.ID == 0 {
		return nil, ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return nil, ErrUnauthorized
	}

	if !user.HasActiveAccess() {
		return nil, ErrAccessExpired
	}

	token, err := uc.generateToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{Token: token, User: user}, nil
}

func (uc *AuthUseCase) generateToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(30 * 24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(uc.jwtSecret))
}