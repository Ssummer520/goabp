package audit

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	Id            uuid.UUID  `json:"id" gorm:"type:char(36);primaryKey"`
	TenantId      *uuid.UUID `json:"tenantId" gorm:"type:char(36);index"`
	UserId        *uuid.UUID `json:"userId" gorm:"type:char(36);index"`
	UserName      string     `json:"userName" gorm:"size:256"`
	Impersonator  *uuid.UUID `json:"impersonatorId" gorm:"type:char(36)"`
	ServiceName   string     `json:"serviceName" gorm:"size:512;index"`
	MethodName    string     `json:"methodName" gorm:"size:256"`
	Parameters    string     `json:"parameters" gorm:"type:text"`
	ReturnValue   string     `json:"returnValue" gorm:"type:text"`
	ExecutionTime time.Time  `json:"executionTime" gorm:"index"`
	Duration      int64      `json:"durationMs"`
	IPAddress     string     `json:"ipAddress" gorm:"size:64"`
	Browser       string     `json:"browser" gorm:"size:512"`
	HttpMethod    string     `json:"httpMethod" gorm:"size:16"`
	Url           string     `json:"url" gorm:"size:2048"`
	Exceptions    string     `json:"exceptions" gorm:"type:text"`
	CustomData    string     `json:"customData" gorm:"type:text"`
}

func (a *AuditLog) SetId(id uuid.UUID) {
	a.Id = id
}

type AuditLogInput struct {
	TenantId      *uuid.UUID
	UserId        *uuid.UUID
	UserName      string
	Impersonator  *uuid.UUID
	ServiceName   string
	MethodName    string
	Parameters    string
	ExecutionTime time.Time
	DurationMs    int64
	IPAddress     string
	Browser       string
	HttpMethod    string
	Url           string
	Exceptions    string
	CustomData    string
}
