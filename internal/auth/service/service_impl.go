package service

import (
	"context"
	"errors"
	"strings"

	"POJ-backend-test/internal/auth/repository"
	"POJ-backend-test/model/dto"
	"POJ-backend-test/model/entity"
	res "POJ-backend-test/pkg/util/response"
	"POJ-backend-test/pkg/util/token"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type serviceImpl struct {
	DB         *gorm.DB
	Repository repository.Repository
}

func NewService(DB *gorm.DB, Repository repository.Repository) Service {
	return &serviceImpl{
		DB:         DB,
		Repository: Repository,
	}
}

func (s *serviceImpl) Register(ctx context.Context, req dto.RegisterRequest) (*dto.UserResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	_, err := s.Repository.FindByEmail(ctx, s.DB, email)
	if err == nil {
		return nil, res.Conflict("Email sudah terdaftar")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := entity.User{
		Name:     strings.TrimSpace(req.Name),
		Email:    email,
		Password: string(hashed),
	}
	if err := s.Repository.Create(ctx, s.DB, &user); err != nil {
		return nil, err
	}

	return toUserResponse(&user), nil
}

func (s *serviceImpl) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := s.Repository.FindByEmail(ctx, s.DB, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, res.Unauthorized("Email atau password salah")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, res.Unauthorized("Email atau password salah")
	}

	t, err := token.Generate(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token: t,
		User:  *toUserResponse(user),
	}, nil
}

func (s *serviceImpl) Me(ctx context.Context, userID uint) (*dto.UserResponse, error) {
	user, err := s.Repository.FindByID(ctx, s.DB, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, res.NotFound("User tidak ditemukan")
		}
		return nil, err
	}
	return toUserResponse(user), nil
}

func toUserResponse(user *entity.User) *dto.UserResponse {
	return &dto.UserResponse{ID: user.ID, Name: user.Name, Email: user.Email}
}
