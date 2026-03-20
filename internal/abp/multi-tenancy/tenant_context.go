package multi_tenancy

import (
	"github.com/google/uuid"
)

type TenantContext struct {
	Current TenantInfo
}

type TenantInfo struct {
	Id       *uuid.UUID
	Name     string
	IsActive bool
}

func (tc *TenantContext) IsAvailable() bool {
	return tc.Current.Id != nil
}

func (tc *TenantContext) GetId() *uuid.UUID {
	return tc.Current.Id
}

func (tc *TenantContext) GetName() string {
	return tc.Current.Name
}

func (tc *TenantContext) IsActive() bool {
	return tc.Current.IsActive
}

func NewTenantContext(id *uuid.UUID, name string) *TenantContext {
	return &TenantContext{
		Current: TenantInfo{
			Id:       id,
			Name:     name,
			IsActive: true,
		},
	}
}
