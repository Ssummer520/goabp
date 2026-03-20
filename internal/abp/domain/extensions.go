package domain

import "github.com/google/uuid"

type IMayHaveTenant interface {
	GetTenantId() *uuid.UUID
	SetTenantId(tid *uuid.UUID)
}

type IMultiTenant interface {
	IMayHaveTenant
	TenantIdIsSet() bool
}

type ISoftDelete interface {
	GetDeletedAt() *SoftDeleteTime
	SetDeletedAt(t *SoftDeleteTime)
	IsDeleted() bool
}

type SoftDeleteTime struct {
	uuid.UUID
}

func (s *SoftDeleteTime) IsZero() bool {
	return s.UUID == uuid.Nil
}
