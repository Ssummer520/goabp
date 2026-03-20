package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AuthOptions struct {
	Enabled bool
}

type AuthMiddleware struct {
	checker IPermissionChecker
	userCtx ICurrentUser
	logger  *zap.Logger
	options AuthOptions
}

func NewAuthMiddleware(checker IPermissionChecker, userCtx ICurrentUser, logger *zap.Logger, opts AuthOptions) *AuthMiddleware {
	return &AuthMiddleware{
		checker: checker,
		userCtx: userCtx,
		logger:  logger,
		options: opts,
	}
}

func (m *AuthMiddleware) RequireAuthentication() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !m.options.Enabled {
			c.Next()
			return
		}

		if !m.userCtx.IsAuthenticated() {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    "UNAUTHORIZED",
				"message": "Authentication is required",
			})
			return
		}
		c.Next()
	}
}

func (m *AuthMiddleware) RequirePermissions(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !m.options.Enabled {
			c.Next()
			return
		}

		if !m.userCtx.IsAuthenticated() {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    "UNAUTHORIZED",
				"message": "Authentication is required",
			})
			return
		}

		granted, err := m.checker.IsGranted(permissions...)
		if err != nil || !granted {
			m.logger.Warn("permission denied",
				zap.Any("userId", m.userCtx.GetId()),
				zap.Strings("required", permissions),
			)
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    "FORBIDDEN",
				"message": "You do not have permission to perform this action",
			})
			return
		}

		c.Next()
	}
}

func (m *AuthMiddleware) RequireSuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !m.userCtx.IsSuperAdmin() {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    "FORBIDDEN",
				"message": "Super admin access required",
			})
			return
		}
		c.Next()
	}
}

func GetUserIdFromContext(c *gin.Context) *uuid.UUID {
	if v, exists := c.Get("userId"); exists {
		if id, ok := v.(*uuid.UUID); ok {
			return id
		}
	}
	return nil
}

func SetUserContext(c *gin.Context, userId *uuid.UUID, userName string, tenantId *uuid.UUID) {
	c.Set("userId", userId)
	c.Set("userName", userName)
	c.Set("tenantId", tenantId)
}
