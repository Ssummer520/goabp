package sample

import (
	"context"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type TodoRepository interface {
	GetById(ctx context.Context, id string) (*Todo, error)
	GetAll(ctx context.Context) ([]Todo, error)
	GetList(ctx context.Context, skip, limit int, filter string) ([]Todo, int64, error)
	Create(ctx context.Context, todo *Todo) error
	Update(ctx context.Context, todo *Todo) error
	Delete(ctx context.Context, id string) error
	Exists(ctx context.Context, id string) (bool, error)
}

type GormTodoRepository struct {
	db *gorm.DB
}

func NewGormTodoRepository(db *gorm.DB) TodoRepository {
	return &GormTodoRepository{db: db}
}

func (r *GormTodoRepository) GetById(ctx context.Context, id string) (*Todo, error) {
	var todo Todo
	if err := r.db.WithContext(ctx).First(&todo, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &todo, nil
}

func (r *GormTodoRepository) GetAll(ctx context.Context) ([]Todo, error) {
	var todos []Todo
	if err := r.db.WithContext(ctx).Find(&todos).Error; err != nil {
		return nil, err
	}
	return todos, nil
}

func (r *GormTodoRepository) GetList(ctx context.Context, skip, limit int, filter string) ([]Todo, int64, error) {
	var todos []Todo
	var total int64
	query := r.db.WithContext(ctx).Model(&Todo{})
	if filter != "" {
		query = query.Where("title LIKE ?", "%"+filter+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Offset(skip).Limit(limit).Find(&todos).Error; err != nil {
		return nil, 0, err
	}
	return todos, total, nil
}

func (r *GormTodoRepository) Create(ctx context.Context, todo *Todo) error {
	return r.db.WithContext(ctx).Create(todo).Error
}

func (r *GormTodoRepository) Update(ctx context.Context, todo *Todo) error {
	return r.db.WithContext(ctx).Save(todo).Error
}

func (r *GormTodoRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&Todo{}, "id = ?", id).Error
}

func (r *GormTodoRepository) Exists(ctx context.Context, id string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&Todo{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

var _ TodoRepository = (*GormTodoRepository)(nil)

func init() {
	// suppress unused import
	_ = uuid.Nil
}
