package repository

import (
	"context"

	"POJ-backend-test/model/base"
	"POJ-backend-test/model/entity"

	"gorm.io/gorm"
)

type Repository interface {
	FindAllByUser(ctx context.Context, db *gorm.DB, userID uint, query base.PaginationQuery) ([]entity.Todo, int64, error)
	FindByIDAndUser(ctx context.Context, db *gorm.DB, id uint, userID uint) (*entity.Todo, error)
	Create(ctx context.Context, db *gorm.DB, todo *entity.Todo) error
	Update(ctx context.Context, db *gorm.DB, todo *entity.Todo) error
	Delete(ctx context.Context, db *gorm.DB, todo *entity.Todo) error
}
