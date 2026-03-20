package multi_tenancy

import (
	"github.com/google/uuid"
)

type Tenant struct {
	Id        uuid.UUID `json:"id" gorm:"type:char(36);primaryKey"`
	Name      string    `json:"name" gorm:"size:128;not null"`
	IsActive  bool      `json:"isActive" gorm:"default:true"`
	CreatedAt uuid.UUID `json:"createdAt"`
}

func NewTenant(name string) *Tenant {
	return &Tenant{
		Id:       uuid.New(),
		Name:     name,
		IsActive: true,
	}
}

func (t *Tenant) Activate() {
	t.IsActive = true
}

func (t *Tenant) Deactivate() {
	t.IsActive = false
}
