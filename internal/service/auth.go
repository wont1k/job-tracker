package service

import (
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/wont1k/job-tracker/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	Create(email, name, passwordHash string) (*models.Users, error)
	GetByEmail(email string) (*models.Users, error)
}

type AuthService struct {
	repo      UserRepository
	jwtSecret []byte
}

func NewAuthService(repo UserRepository, jwtSecret string) *AuthService {
	return &AuthService{repo: repo, jwtSecret: []byte(jwtSecret)}
}

func (s *AuthService) Register(input models.CreateUsersInput) (*models.Users, error) {
	if err := validateRequiredText("name", input.Name, 25); err != nil {
		return nil, err
	}
	if err := validateRequiredText("email", input.Email, 255); err != nil {
		return nil, err
	}
	address, err := mail.ParseAddress(input.Email)
	if err != nil || address.Address != input.Email {
		return nil, fmt.Errorf("%w: email is invalid", models.ErrValidation)
	}
	if strings.TrimSpace(input.Password) == "" || (len(input.Password) < 8 || len(input.Password) > 72) {
		return nil, fmt.Errorf("%w: password is required", models.ErrValidation)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(input.Email, input.Name, string(hash))
}

func (s *AuthService) Login(email, password string) (string, error) {
	user, err := s.repo.GetByEmail(email)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return "", models.ErrUnauthorized
		}
		return "", err
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", models.ErrUnauthorized
	}
	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(user.ID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
}

func (s *AuthService) ParseToken(tokenString string) (int, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		return s.jwtSecret, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return 0, models.ErrUnauthorized
	}
	return strconv.Atoi(claims.Subject)
}
