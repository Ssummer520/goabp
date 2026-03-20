package data

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DataFilter struct {
	enableSoftDelete  bool
	enableMultiTenant bool
	tenantId          *uuid.UUID
}

func NewDataFilter() *DataFilter {
	return &DataFilter{}
}

func (f *DataFilter) EnableSoftDelete() {
	f.enableSoftDelete = true
}

func (f *DataFilter) DisableSoftDelete() {
	f.enableSoftDelete = false
}

func (f *DataFilter) IsSoftDeleteEnabled() bool {
	return f.enableSoftDelete
}

func (f *DataFilter) EnableMultiTenant() {
	f.enableMultiTenant = true
}

func (f *DataFilter) DisableMultiTenant() {
	f.enableMultiTenant = false
}

func (f *DataFilter) IsMultiTenantEnabled() bool {
	return f.enableMultiTenant
}

func (f *DataFilter) SetTenantId(id *uuid.UUID) {
	f.tenantId = id
}

func (f *DataFilter) GetTenantId() *uuid.UUID {
	return f.tenantId
}

type DataFilterContext struct {
	Filters map[string]*DataFilter
}

func NewDataFilterContext() *DataFilterContext {
	return &DataFilterContext{
		Filters: make(map[string]*DataFilter),
	}
}

func (ctx *DataFilterContext) GetFilter(name string) *DataFilter {
	if f, ok := ctx.Filters[name]; ok {
		return f
	}
	f := NewDataFilter()
	ctx.Filters[name] = f
	return f
}

func GetDataFilterFromContext(c *gin.Context) *DataFilter {
	if v, ok := c.Get("dataFilter"); ok {
		if f, ok := v.(*DataFilter); ok {
			return f
		}
	}
	return nil
}

func SetDataFilterInContext(c *gin.Context, filter *DataFilter) {
	c.Set("dataFilter", filter)
}

func RequireDataFilter(ctx context.Context) (*DataFilter, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return nil, fmt.Errorf("context is not a gin context")
	}
	filter := GetDataFilterFromContext(ginCtx)
	if filter == nil {
		filter = NewDataFilter()
		SetDataFilterInContext(ginCtx, filter)
	}
	return filter, nil
}
