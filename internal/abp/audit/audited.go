package audit

import (
	"time"

	"github.com/google/uuid"
)

type IAuditedObject interface {
	GetCreatorId() *uuid.UUID
	GetCreationTime() time.Time
	GetModifierId() *uuid.UUID
	GetModificationTime() *time.Time
}

type AuditedEntity struct {
	CreatorId        *uuid.UUID `json:"creatorId" gorm:"type:char(36);index"`
	CreationTime     time.Time  `json:"creationTime" gorm:"index"`
	ModifierId       *uuid.UUID `json:"modifierId" gorm:"type:char(36)"`
	ModificationTime *time.Time `json:"modificationTime"`
}

func (a *AuditedEntity) GetCreatorId() *uuid.UUID        { return a.CreatorId }
func (a *AuditedEntity) GetCreationTime() time.Time      { return a.CreationTime }
func (a *AuditedEntity) GetModifierId() *uuid.UUID       { return a.ModifierId }
func (a *AuditedEntity) GetModificationTime() *time.Time { return a.ModificationTime }

type IMayBeCreator interface {
	GetCreatorId() *uuid.UUID
}

type IMayBeModifier interface {
	GetModifierId() *uuid.UUID
	GetModificationTime() *time.Time
}

type CreationAuditedEntity struct {
	CreatorId    *uuid.UUID `json:"creatorId" gorm:"type:char(36);index"`
	CreationTime time.Time  `json:"creationTime" gorm:"index"`
}

func (c *CreationAuditedEntity) GetCreatorId() *uuid.UUID   { return c.CreatorId }
func (c *CreationAuditedEntity) GetCreationTime() time.Time { return c.CreationTime }

type FullAuditedEntity struct {
	CreatorId        *uuid.UUID `json:"creatorId" gorm:"type:char(36);index"`
	CreationTime     time.Time  `json:"creationTime" gorm:"index"`
	ModifierId       *uuid.UUID `json:"modifierId" gorm:"type:char(36)"`
	ModificationTime *time.Time `json:"modificationTime"`
}

func (f *FullAuditedEntity) GetCreatorId() *uuid.UUID        { return f.CreatorId }
func (f *FullAuditedEntity) GetCreationTime() time.Time      { return f.CreationTime }
func (f *FullAuditedEntity) GetModifierId() *uuid.UUID       { return f.ModifierId }
func (f *FullAuditedEntity) GetModificationTime() *time.Time { return f.ModificationTime }
