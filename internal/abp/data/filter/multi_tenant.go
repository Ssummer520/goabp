package data

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IMayHaveTenant interface {
	GetTenantId() *uuid.UUID
}

type IMultiTenant interface {
	IMayHaveTenant
}

type TenantAwareRepository struct {
	db       *gorm.DB
	tenantId *uuid.UUID
}

func NewTenantAwareRepository(db *gorm.DB, tenantId *uuid.UUID) *TenantAwareRepository {
	return &TenantAwareRepository{db: db, tenantId: tenantId}
}

func (r *TenantAwareRepository) applyTenantScope(query *gorm.DB) *gorm.DB {
	if r.tenantId != nil {
		return query.Where("tenant_id = ?", r.tenantId)
	}
	return query
}

func (r *TenantAwareRepository) applySoftDelete(query *gorm.DB) *gorm.DB {
	return query.Where("deleted_at IS NULL")
}

func (r *TenantAwareRepository) ApplyScopes(query *gorm.DB) *gorm.DB {
	q := r.applySoftDelete(query)
	return r.applyTenantScope(q)
}
