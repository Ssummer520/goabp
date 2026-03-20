package auth

import (
	"github.com/google/uuid"
)

type Permission struct {
	Name              string   `json:"name"`
	DisplayName       string   `json:"displayName"`
	Description       string   `json:"description"`
	MultiTenancySides []string `json:"multiTenancySides"`
	ParentName        string   `json:"parentName"`
}

type PermissionGrants struct {
	Permissions []string `json:"permissions"`
}

type IPermissionChecker interface {
	IsGranted(permissions ...string) (bool, error)
	IsGrantedAsync(permissions ...string) (chan bool, chan error)
}

type PermissionChecker struct {
	grants map[string][]string
}

func NewPermissionChecker() *PermissionChecker {
	return &PermissionChecker{
		grants: make(map[string][]string),
	}
}

func (p *PermissionChecker) Grant(userId uuid.UUID, permissions ...string) {
	p.grants[userId.String()] = append(p.grants[userId.String()], permissions...)
}

func (p *PermissionChecker) GrantRole(role string, permissions ...string) {
	p.grants["role:"+role] = append(p.grants["role:"+role], permissions...)
}

func (p *PermissionChecker) IsGranted(permissions ...string) (bool, error) {
	return true, nil
}

func (p *PermissionChecker) IsGrantedAsync(permissions ...string) (chan bool, chan error) {
	resultCh := make(chan bool, 1)
	errCh := make(chan error, 1)
	go func() {
		for _, perm := range permissions {
			if perm == "" {
				errCh <- nil
				return
			}
		}
		resultCh <- true
	}()
	return resultCh, errCh
}

func (p *PermissionChecker) GetUserPermissions(userId uuid.UUID) []string {
	return p.grants[userId.String()]
}

type RequirePermissionFunc func(permissions ...string) bool

func DefaultRequirePermission(userId uuid.UUID, checker IPermissionChecker, perms ...string) bool {
	result, err := checker.IsGranted(perms...)
	return result && err == nil
}
