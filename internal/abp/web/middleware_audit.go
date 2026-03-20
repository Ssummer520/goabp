package web

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AuditMiddleware struct {
	logger     *zap.Logger
	auditStore any
	enabled    bool
	logMethod  bool
	logParams  bool
	logResult  bool
}

func NewAuditMiddleware(logger *zap.Logger) *AuditMiddleware {
	return &AuditMiddleware{
		logger:    logger,
		enabled:   true,
		logMethod: true,
		logParams: true,
	}
}

func (m *AuditMiddleware) SetEnabled(enabled bool) {
	m.enabled = enabled
}

func (m *AuditMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !m.enabled {
			c.Next()
			return
		}

		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method
		clientIP := c.ClientIP()

		c.Next()

		duration := time.Since(start)
		statusCode := c.Writer.Status()

		fields := []zap.Field{
			zap.String("method", method),
			zap.String("path", path),
			zap.String("ip", clientIP),
			zap.Int("status", statusCode),
			zap.Duration("duration", duration),
			zap.String("userAgent", c.Request.UserAgent()),
		}

		if userId, exists := c.Get("userId"); exists {
			if uid, ok := userId.(*uuid.UUID); ok && uid != nil {
				fields = append(fields, zap.Stringer("userId", *uid))
			}
		}

		if statusCode >= 500 {
			m.logger.Error("http request completed", fields...)
		} else if statusCode >= 400 {
			m.logger.Warn("http request completed", fields...)
		} else {
			m.logger.Info("http request completed", fields...)
		}
	}
}

func AuditLog(c *gin.Context, start time.Time, fields ...zap.Field) {
	duration := time.Since(start)
	defaultFields := []zap.Field{
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.Duration("duration", duration),
		zap.Int("status", c.Writer.Status()),
	}
	defaultFields = append(defaultFields, fields...)
}
