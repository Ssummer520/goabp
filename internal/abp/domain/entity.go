package domain

import (
	"reflect"
	"time"

	"github.com/google/uuid"
)

type Entity interface {
	Equals(other any) bool
	GetId() uuid.UUID
}

type EntityBase[T any] struct {
	Id           uuid.UUID `json:"id" gorm:"type:char(36);primaryKey"`
	CreationTime time.Time `json:"creationTime" gorm:"autoCreateTime"`
}

func (e *EntityBase[T]) GetId() uuid.UUID {
	return e.Id
}

func (e *EntityBase[T]) Equals(other any) bool {
	if other == nil {
		return false
	}
	otherEntity, ok := other.(Entity)
	if !ok {
		return false
	}
	if e.Id == uuid.Nil || otherEntity.GetId() == uuid.Nil {
		return reflect.ValueOf(e).Pointer() == reflect.ValueOf(other).Pointer()
	}
	return e.Id == otherEntity.GetId()
}

func NewEntityId() uuid.UUID {
	return uuid.New()
}

func (e *EntityBase[T]) SetId(id uuid.UUID) {
	e.Id = id
}
