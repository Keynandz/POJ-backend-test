package service

import (
	"context"

	"POJ-backend-test/model/base"
	"POJ-backend-test/model/dto"
	"POJ-backend-test/model/entity"
)

type Service interface {
	GetAll(ctx context.Context, userID uint, query base.PaginationQuery) ([]entity.Todo, *base.PaginationInfo, error)
	GetByID(ctx context.Context, userID uint, id uint) (*entity.Todo, error)
	Create(ctx context.Context, userID uint, req dto.TodoRequest) (*entity.Todo, error)
	Update(ctx context.Context, userID uint, id uint, req dto.TodoRequest) (*entity.Todo, error)
	Delete(ctx context.Context, userID uint, id uint) error
}
