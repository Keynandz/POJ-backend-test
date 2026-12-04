package service

import (
	"context"
	"errors"
	"strings"

	"POJ-backend-test/internal/todo/repository"
	"POJ-backend-test/model/base"
	"POJ-backend-test/model/dto"
	"POJ-backend-test/model/entity"
	res "POJ-backend-test/pkg/util/response"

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

func (s *serviceImpl) GetAll(ctx context.Context, userID uint, query base.PaginationQuery) ([]entity.Todo, *base.PaginationInfo, error) {
	query.Normalize()

	todos, total, err := s.Repository.FindAllByUser(ctx, s.DB, userID, query)
	if err != nil {
		return nil, nil, err
	}

	return todos, base.NewPaginationInfo(query, total), nil
}

func (s *serviceImpl) GetByID(ctx context.Context, userID uint, id uint) (*entity.Todo, error) {
	return s.findTodo(ctx, userID, id)
}

func (s *serviceImpl) Create(ctx context.Context, userID uint, req dto.TodoRequest) (*entity.Todo, error) {
	todo := entity.Todo{
		UserID:      userID,
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
	}
	if req.IsCompleted != nil {
		todo.IsCompleted = *req.IsCompleted
	}

	if err := s.Repository.Create(ctx, s.DB, &todo); err != nil {
		return nil, err
	}
	return &todo, nil
}

func (s *serviceImpl) Update(ctx context.Context, userID uint, id uint, req dto.TodoRequest) (*entity.Todo, error) {
	todo, err := s.findTodo(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	todo.Title = strings.TrimSpace(req.Title)
	todo.Description = strings.TrimSpace(req.Description)
	if req.IsCompleted != nil {
		todo.IsCompleted = *req.IsCompleted
	}

	if err := s.Repository.Update(ctx, s.DB, todo); err != nil {
		return nil, err
	}
	return todo, nil
}

func (s *serviceImpl) Delete(ctx context.Context, userID uint, id uint) error {
	todo, err := s.findTodo(ctx, userID, id)
	if err != nil {
		return err
	}
	return s.Repository.Delete(ctx, s.DB, todo)
}

func (s *serviceImpl) findTodo(ctx context.Context, userID uint, id uint) (*entity.Todo, error) {
	todo, err := s.Repository.FindByIDAndUser(ctx, s.DB, id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, res.NotFound("Todo tidak ditemukan")
		}
		return nil, err
	}
	return todo, nil
}
