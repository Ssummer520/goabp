package multi_tenancy

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TenantResolver interface {
	Resolve(c *gin.Context) *uuid.UUID
}

type HeaderTenantResolver struct {
	headerName string
}

func NewHeaderTenantResolver(headerName string) *HeaderTenantResolver {
	return &HeaderTenantResolver{headerName: headerName}
}

func (r *HeaderTenantResolver) Resolve(c *gin.Context) *uuid.UUID {
	val := c.GetHeader(r.headerName)
	if val == "" {
		return nil
	}
	id, err := uuid.Parse(val)
	if err != nil {
		return nil
	}
	return &id
}

type HostTenantResolver struct{}

func NewHostTenantResolver() *HostTenantResolver {
	return &HostTenantResolver{}
}

func (r *HostTenantResolver) Resolve(c *gin.Context) *uuid.UUID {
	return nil
}

type QueryTenantResolver struct {
	queryKey string
}

func NewQueryTenantResolver(key string) *QueryTenantResolver {
	return &QueryTenantResolver{queryKey: key}
}

func (r *QueryTenantResolver) Resolve(c *gin.Context) *uuid.UUID {
	val := c.Query(r.queryKey)
	if val == "" {
		return nil
	}
	id, err := uuid.Parse(val)
	if err != nil {
		return nil
	}
	return &id
}

type CompositeTenantResolver struct {
	resolvers []TenantResolver
}

func NewCompositeTenantResolver(resolvers ...TenantResolver) *CompositeTenantResolver {
	return &CompositeTenantResolver{resolvers: resolvers}
}

func (c *CompositeTenantResolver) Resolve(c *gin.Context) *uuid.UUID {
	for _, r := range c.resolvers {
		if tid := r.Resolve(c); tid != nil {
			return tid
		}
	}
	return nil
}

func GetTenantIdFromRequest(c *gin.Context, resolvers ...TenantResolver) *uuid.UUID {
	if len(resolvers) == 0 {
		resolvers = []TenantResolver{NewHeaderTenantResolver("X-Tenant-Id")}
	}
	return resolvers[0].Resolve(c)
}

func TenantNotFoundResponse(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
		"code":    "TENANT_NOT_FOUND",
		"message": "Tenant identifier is required",
	})
}
