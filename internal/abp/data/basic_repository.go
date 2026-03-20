package data

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IRepository[T any, ID comparable] interface {
	Get(ctx context.Context, id ID) (*T, error)
	GetOrNull(ctx context.Context, id ID) (*T, error)
	Insert(ctx context.Context, entity *T) error
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id ID) error
	DeleteAll(ctx context.Context, ids []ID) error
	Count(ctx context.Context) (int64, error)
	Exists(ctx context.Context, id ID) (bool, error)
	GetAll(ctx context.Context) ([]*T, error)
	First(ctx context.Context) (*T, error)
}

type BasicRepository[T any, ID comparable] struct {
	db *gorm.DB
}

func NewBasicRepository[T any, ID comparable](db *gorm.DB) *BasicRepository[T, ID] {
	return &BasicRepository[T, ID]{db: db}
}

func (r *BasicRepository[T, ID]) Get(ctx context.Context, id ID) (*T, error) {
	var entity T
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

func (r *BasicRepository[T, ID]) GetOrNull(ctx context.Context, id ID) (*T, error) {
	var entity T
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &entity, nil
}

func (r *BasicRepository[T, ID]) Insert(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

func (r *BasicRepository[T, ID]) Update(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Save(entity).Error
}

func (r *BasicRepository[T, ID]) Delete(ctx context.Context, id ID) error {
	return r.db.WithContext(ctx).Delete(new(T), id).Error
}

func (r *BasicRepository[T, ID]) DeleteAll(ctx context.Context, ids []ID) error {
	return r.db.WithContext(ctx).Delete(new(T), ids).Error
}

func (r *BasicRepository[T, ID]) Count(ctx context.Context) (int64, error) {
	var count int64
	return count, r.db.WithContext(ctx).Model(new(T)).Count(&count).Error
}

func (r *BasicRepository[T, ID]) Exists(ctx context.Context, id ID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(new(T)).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *BasicRepository[T, ID]) GetAll(ctx context.Context) ([]*T, error) {
	var entities []*T
	return entities, r.db.WithContext(ctx).Find(&entities).Error
}

func (r *BasicRepository[T, ID]) First(ctx context.Context) (*T, error) {
	var entity T
	if err := r.db.WithContext(ctx).First(&entity).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

type IFullAuditedRepository[T any, ID comparable] interface {
	IRepository[T, ID]
	SoftDelete(ctx context.Context, id ID) error
	SoftDeleteAll(ctx context.Context, ids []ID) error
	Undelete(ctx context.Context, id ID) error
}

type FullAuditedRepository[T any, ID comparable] struct {
	*BasicRepository[T, ID]
}

func NewFullAuditedRepository[T any, ID comparable](db *gorm.DB) *FullAuditedRepository[T, ID] {
	return &FullAuditedRepository[T, ID]{
		BasicRepository: NewBasicRepository[T, ID](db),
	}
}

func (r *FullAuditedRepository[T, ID]) SoftDelete(ctx context.Context, id ID) error {
	return r.db.WithContext(ctx).Delete(new(T), id).Error
}

func (r *FullAuditedRepository[T, ID]) SoftDeleteAll(ctx context.Context, ids []ID) error {
	return r.db.WithContext(ctx).Delete(new(T), ids).Error
}

func (r *FullAuditedRepository[T, ID]) Undelete(ctx context.Context, id ID) error {
	return r.db.WithContext(ctx).Unscoped().First(new(T), id).Error
}
