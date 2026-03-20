package auth

import (
	"context"

	"github.com/google/uuid"
)

type ICurrentUserService interface {
	GetCurrentUser() ICurrentUser
	GetUserId() *uuid.UUID
	GetUserName() string
	GetTenantId() *uuid.UUID
	IsAuthenticated() bool
}

type currentUserService struct {
	user ICurrentUser
}

func NewCurrentUserService(user ICurrentUser) ICurrentUserService {
	return &currentUserService{user: user}
}

func (s *currentUserService) GetCurrentUser() ICurrentUser { return s.user }
func (s *currentUserService) GetUserId() *uuid.UUID        { return s.user.GetId() }
func (s *currentUserService) GetUserName() string          { return s.user.GetUserName() }
func (s *currentUserService) GetTenantId() *uuid.UUID      { return s.user.GetTenantId() }
func (s *currentUserService) IsAuthenticated() bool        { return s.user.IsAuthenticated() }

type AnonymousUser struct{}

func (a *AnonymousUser) GetId() *uuid.UUID       { return nil }
func (a *AnonymousUser) GetUserName() string     { return "" }
func (a *AnonymousUser) GetTenantId() *uuid.UUID { return nil }
func (a *AnonymousUser) IsAuthenticated() bool   { return false }
func (a *AnonymousUser) IsSuperAdmin() bool      { return false }

type AuthenticatedUser struct {
	Id            *uuid.UUID
	UserName      string
	TenantId      *uuid.UUID
	IsSuperAdmin_ bool
}

func (u *AuthenticatedUser) GetId() *uuid.UUID       { return u.Id }
func (u *AuthenticatedUser) GetUserName() string     { return u.UserName }
func (u *AuthenticatedUser) GetTenantId() *uuid.UUID { return u.TenantId }
func (u *AuthenticatedUser) IsAuthenticated() bool   { return true }
func (u *AuthenticatedUser) IsSuperAdmin() bool      { return u.IsSuperAdmin_ }

func NewAuthenticatedUser(id uuid.UUID, userName string, tenantId *uuid.UUID) *AuthenticatedUser {
	return &AuthenticatedUser{
		Id:       &id,
		UserName: userName,
		TenantId: tenantId,
	}
}

func GetCurrentUserId(ctx context.Context) *uuid.UUID {
	return nil
}
