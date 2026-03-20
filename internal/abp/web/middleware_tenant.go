package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/alan/goabp/internal/abp/multi-tenancy"
)

type TenantMiddleware struct {
	resolver multi_tenancy.TenantResolver
	enabled  bool
}

func NewTenantMiddleware(resolver multi_tenancy.TenantResolver) *TenantMiddleware {
	return &TenantMiddleware{
		resolver: resolver,
		enabled:  true,
	}
}

func (m *TenantMiddleware) SetEnabled(enabled bool) {
	m.enabled = enabled
}

func (m *TenantMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !m.enabled {
			c.Next()
			return
		}

		tid := m.resolver.Resolve(c)
		c.Set("tenantId", tid)
		c.Next()
	}
}

func GetTenantId(c *gin.Context) *uuid.UUID {
	if v, exists := c.Get("tenantId"); exists {
		if tid, ok := v.(*uuid.UUID); ok {
			return tid
		}
	}
	return nil
}

func SetTenantId(c *gin.Context, tid *uuid.UUID) {
	c.Set("tenantId", tid)
}

func RequireTenant(c *gin.Context) *uuid.UUID {
	tid := GetTenantId(c)
	if tid == nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"code":    "TENANT_REQUIRED",
			"message": "Tenant identifier is required for this operation",
		})
		return nil
	}
	return tid
}
