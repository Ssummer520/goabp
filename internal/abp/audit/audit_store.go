package audit

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditStore interface {
	Save(ctx context.Context, log *AuditLog) error
}

type GormAuditStore struct {
	db *gorm.DB
}

func NewGormAuditStore(db *gorm.DB) AuditStore {
	return &GormAuditStore{db: db}
}

func (s *GormAuditStore) Save(ctx context.Context, log *AuditLog) error {
	return s.db.WithContext(ctx).Create(log).Error
}

type AuditScope struct {
	IsEnabled bool
	UserId    *uuid.UUID
	UserName  string
	TenantId  *uuid.UUID
	IPAddress string
	Browser   string
}

func NewAuditScope(userId *uuid.UUID, userName string, tenantId, ip, browser string) *AuditScope {
	tid := tenantId
	if tid != "" {
		parsed, err := uuid.Parse(tid)
		if err == nil {
			tid = parsed.String()
		}
	}
	return &AuditScope{
		IsEnabled: true,
		UserId:    userId,
		UserName:  userName,
	}
}

type AuditInfo struct {
	ServiceName string
	MethodName  string
	Parameters  string
	StartTime   time.Time
	EndTime     time.Time
	Duration    time.Duration
	IPAddress   string
	Browser     string
	HttpMethod  string
	Url         string
	Exceptions  string
	ReturnValue string
	TenantId    *uuid.UUID
	UserId      *uuid.UUID
	UserName    string
	CustomData  string
}

func (a *AuditInfo) ToAuditLog() *AuditLog {
	log := &AuditLog{
		Id:            uuid.New(),
		TenantId:      a.TenantId,
		UserId:        a.UserId,
		UserName:      a.UserName,
		ServiceName:   a.ServiceName,
		MethodName:    a.MethodName,
		Parameters:    a.Parameters,
		ExecutionTime: a.StartTime,
		Duration:      a.Duration.Milliseconds(),
		IPAddress:     a.IPAddress,
		Browser:       a.Browser,
		HttpMethod:    a.HttpMethod,
		Url:           a.Url,
		Exceptions:    a.Exceptions,
		ReturnValue:   a.ReturnValue,
		CustomData:    a.CustomData,
	}
	return log
}

var _ AuditStore = (*GormAuditStore)(nil)
