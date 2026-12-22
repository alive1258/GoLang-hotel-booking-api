package service

import (
	"errors"
	"strings"

	"hotel-booking-api/internal/config"
	"hotel-booking-api/internal/dto"
	"hotel-booking-api/internal/models"
	"hotel-booking-api/internal/repository"
	"hotel-booking-api/internal/utils"
)

type AuthService struct {
	users *repository.UserRepository
	cfg   *config.Config
}

func NewAuthService(users *repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{users: users, cfg: cfg}
}

var (
	ErrEmailTaken    = errors.New("email already registered")
	ErrInvalidCreds  = errors.New("invalid email or password")
)

func (s *AuthService) Register(req dto.RegisterRequest) (*dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	existing, err := s.users.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrEmailTaken
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:     strings.TrimSpace(req.Name),
		Email:    email,
		Password: hash,
		Phone:    req.Phone,
		Role:     models.RoleGuest,
	}
	if err := s.users.Create(user); err != nil {
		return nil, err
	}

	token, err := utils.GenerateToken(s.cfg.JWTSecret, user.ID, user.Email, string(user.Role), s.cfg.JWTExpiryHours)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{Token: token, User: user}, nil
}

func (s *AuthService) Login(req dto.LoginRequest) (*dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := s.users.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil || !utils.CheckPassword(user.Password, req.Password) {
		return nil, ErrInvalidCreds
	}

	token, err := utils.GenerateToken(s.cfg.JWTSecret, user.ID, user.Email, string(user.Role), s.cfg.JWTExpiryHours)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{Token: token, User: user}, nil
}

func (s *AuthService) GetByID(id string) (*models.User, error) {
	return s.users.FindByID(id)
}