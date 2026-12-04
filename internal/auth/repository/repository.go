package repository

import (
	"context"

	"POJ-backend-test/model/entity"

	"gorm.io/gorm"
)

type Repository interface {
	FindByEmail(ctx context.Context, db *gorm.DB, email string) (*entity.User, error)
	FindByID(ctx context.Context, db *gorm.DB, id uint) (*entity.User, error)
	Create(ctx context.Context, db *gorm.DB, user *entity.User) error
}
