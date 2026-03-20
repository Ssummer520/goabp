package data

import (
	"context"
	"fmt"
)

type IUnitOfWork interface {
	Start(ctx context.Context) (context.Context, func() error)
	Complete(ctx context.Context, fn func() error) error
	GetDB() any
}

type GormUnitOfWork struct {
	db any
}

func NewGormUnitOfWork(db interface{}) *GormUnitOfWork {
	return &GormUnitOfWork{db: db}
}

func (u *GormUnitOfWork) GetDB() any {
	return u.db
}

func WithTx(ctx context.Context, db interface{}, fn func(txCtx context.Context) error) error {
	return nil
}

type UnitOfWorkOptions struct {
	IsTransactional bool
	IsolationLevel  string
}

func DefaultUnitOfWorkOptions() *UnitOfWorkOptions {
	return &UnitOfWorkOptions{
		IsTransactional: true,
	}
}

type UnitOfWork interface {
	Start() error
	Commit() error
	Rollback() error
	GetContext() context.Context
}

type SimpleUnitOfWork struct {
	ctx  context.Context
	opts *UnitOfWorkOptions
}

func NewSimpleUnitOfWork(opts *UnitOfWorkOptions) *SimpleUnitOfWork {
	return &SimpleUnitOfWork{
		ctx:  context.Background(),
		opts: opts,
	}
}

func (u *SimpleUnitOfWork) Start() error {
	return nil
}

func (u *SimpleUnitOfWork) Commit() error {
	return nil
}

func (u *SimpleUnitOfWork) Rollback() error {
	return nil
}

func (u *SimpleUnitOfWork) GetContext() context.Context {
	return u.ctx
}

func BuildQueryable[T any](ctx context.Context, query *QueryObject) (*QueryObject, error) {
	if query == nil {
		query = &QueryObject{}
	}
	return query, nil
}

type QueryObject struct {
	Filter         string
	Sorting        string
	SkipCount      int
	MaxResultCount int
}

func (q *QueryObject) Validate() error {
	if q.MaxResultCount <= 0 {
		q.MaxResultCount = 10
	}
	if q.MaxResultCount > 1000 {
		return fmt.Errorf("maxResultCount cannot exceed 1000")
	}
	if q.SkipCount < 0 {
		return fmt.Errorf("skipCount cannot be negative")
	}
	return nil
}
