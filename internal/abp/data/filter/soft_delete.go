package data

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ISoftDelete interface {
	GetDeletedAt() *time.Time
}

type ISoftDeleteEntity interface {
	ISoftDelete
}

type SoftDeleteScope struct {
	disabled bool
}

func NewSoftDeleteScope() *SoftDeleteScope {
	return &SoftDeleteScope{}
}

func (s *SoftDeleteScope) IsEnabled() bool {
	return !s.disabled
}

func (s *SoftDeleteScope) Disable() {
	s.disabled = true
}

func (s *SoftDeleteScope) Enable() {
	s.disabled = false
}

func ApplySoftDeleteScope(db *gorm.DB) *gorm.DB {
	return db.Where("deleted_at IS NULL")
}

type MultiTenantScope struct {
	disabled bool
	tenantId *uuid.UUID
}

func NewMultiTenantScope(tenantId *uuid.UUID) *MultiTenantScope {
	return &MultiTenantScope{
		tenantId: tenantId,
	}
}

func (s *MultiTenantScope) IsEnabled() bool {
	return !s.disabled && s.tenantId != nil
}

func (s *MultiTenantScope) Disable() {
	s.disabled = true
}

func (s *MultiTenantScope) Enable() {
	s.disabled = false
}

func (s *MultiTenantScope) GetTenantId() *uuid.UUID {
	return s.tenantId
}

func ApplyMultiTenantScope(db *gorm.DB, tenantId *uuid.UUID) *gorm.DB {
	if tenantId == nil {
		return db
	}
	return db.Where("tenant_id = ?", tenantId)
}
