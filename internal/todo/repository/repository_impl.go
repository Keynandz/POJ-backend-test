package repository

import (
	"context"
	"strings"

	"POJ-backend-test/model/base"
	"POJ-backend-test/model/entity"

	"gorm.io/gorm"
)

type repositoryImpl struct{}

func NewRepository() Repository {
	return &repositoryImpl{}
}

func (r *repositoryImpl) FindAllByUser(ctx context.Context, db *gorm.DB, userID uint, query base.PaginationQuery) ([]entity.Todo, int64, error) {
	todos := []entity.Todo{}
	var total int64

	q := db.WithContext(ctx).Model(&entity.Todo{}).Where("user_id = ?", userID)

	if search := strings.TrimSpace(query.Search); search != "" {
		like := "%" + search + "%"
		q = q.Where("title ILIKE ? OR description ILIKE ?", like, like)
	}

	switch query.Status {
	case "completed":
		q = q.Where("is_completed = ?", true)
	case "pending":
		q = q.Where("is_completed = ?", false)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := q.Order("created_at DESC").
		Limit(query.Limit).
		Offset(query.Offset()).
		Find(&todos).Error

	return todos, total, err
}

func (r *repositoryImpl) FindByIDAndUser(ctx context.Context, db *gorm.DB, id uint, userID uint) (*entity.Todo, error) {
	var todo entity.Todo
	if err := db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&todo).Error; err != nil {
		return nil, err
	}
	return &todo, nil
}

func (r *repositoryImpl) Create(ctx context.Context, db *gorm.DB, todo *entity.Todo) error {
	return db.WithContext(ctx).Create(todo).Error
}

func (r *repositoryImpl) Update(ctx context.Context, db *gorm.DB, todo *entity.Todo) error {
	return db.WithContext(ctx).Save(todo).Error
}

func (r *repositoryImpl) Delete(ctx context.Context, db *gorm.DB, todo *entity.Todo) error {
	return db.WithContext(ctx).Delete(todo).Error
}
