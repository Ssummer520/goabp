package audit

import (
	"context"

	"github.com/google/uuid"
)

type ICurrentUser interface {
	GetId() *uuid.UUID
	GetUserName() string
	GetTenantId() *uuid.UUID
	IsAuthenticated() bool
	IsSuperAdmin() bool
}
