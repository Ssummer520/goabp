package dto

import (
	"context"
	"github.com/google/uuid"
)

type ICrudAppService[TGetOutput interface{}, TGetListInput interface{}, TCreateInput interface{}, TUpdateInput interface{}, TKey comparable] interface {
	Get(ctx context.Context, id TKey) (TGetOutput, error)
	GetList(ctx context.Context, input TGetListInput) (*PagedResultDto[TGetOutput], error)
	Create(ctx context.Context, input TCreateInput) (TGetOutput, error)
	Update(ctx context.Context, id TKey, input TUpdateInput) (TGetOutput, error)
	Delete(ctx context.Context, id TKey) error
}

type IPagedResultRequest interface {
	GetSkipCount() int
	GetMaxResultCount() int
}

type ISortedResultRequest interface {
	GetSorting() string
}
